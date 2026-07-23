package config

import (
	"fmt"
	"os"
	"text/template"

	"github.com/BurntSushi/toml"

	"github.com/cozybadgerde/peek/internal/theme"
)

// Problem is a single config issue found by Validate. Field locates it (e.g.
// "theme", "connections.web.command", "sources[1].type"); Field is empty for
// file-level problems like a parse error.
type Problem struct {
	Field   string
	Message string
}

func (p Problem) String() string {
	if p.Field == "" {
		return p.Message
	}
	return p.Field + ": " + p.Message
}

// Report is the outcome of validating a config file.
type Report struct {
	Path string
	// UsedDefaults is true when no file exists at Path: peek falls back to the
	// zero-config Default(), which is valid by construction, so there is nothing
	// to validate.
	UsedDefaults bool
	Problems     []Problem
}

// OK reports whether the config has no problems.
func (r *Report) OK() bool { return len(r.Problems) == 0 }

// Validate checks that a hand-edited config is sane without contacting any
// source: the TOML parses and has no unknown keys, theme names are valid,
// source types are known (knownSourceTypes, from source.KnownTypes) and each
// source has a path, every connection command template compiles, and every
// connection_order entry names a defined preset. A missing file is not a
// problem — peek uses the defaults —
// and is reported via Report.UsedDefaults. The error return is reserved for
// unexpected I/O failures (e.g. an unreadable file), not config mistakes.
func Validate(path string, knownSourceTypes []string) (*Report, error) {
	path = ResolvedPath(path)
	rep := &Report{Path: path}

	// #nosec G304 -- path is the user's own config (--config flag or discovery).
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			rep.UsedDefaults = true
			return rep, nil
		}
		return nil, fmt.Errorf("reading config %s: %w", path, err)
	}

	var cfg Config
	md, err := toml.Decode(string(raw), &cfg)
	if err != nil {
		rep.Problems = append(rep.Problems, Problem{Message: "invalid TOML: " + err.Error()})
		return rep, nil
	}
	// Unknown keys are almost always typos in a hand-edited file.
	for _, key := range md.Undecoded() {
		rep.Problems = append(rep.Problems, Problem{Field: key.String(), Message: "unknown key"})
	}

	// Normalize so the connection/order checks see the same presets peek will use
	// at runtime (empty connections inherit the defaults; an empty
	// connection_order is derived from them). A path that references an unset
	// variable is a problem to report, not a hard failure; connections are
	// normalized before that check, so the remaining checks still run.
	if err := cfg.normalize(); err != nil {
		rep.Problems = append(rep.Problems, Problem{Message: err.Error()})
	}

	rep.Problems = append(rep.Problems, cfg.themeProblems()...)
	rep.Problems = append(rep.Problems, cfg.sourceProblems(knownSourceTypes)...)
	rep.Problems = append(rep.Problems, cfg.connectionProblems()...)
	rep.Problems = append(rep.Problems, cfg.connectionOrderProblems()...)

	return rep, nil
}

func (c *Config) themeProblems() []Problem {
	valid := map[string]bool{}
	for _, name := range theme.List() {
		valid[name] = true
	}
	var ps []Problem
	// theme may also be the adaptive sentinel; theme_dark/theme_light must be
	// concrete. Empty means "use the default", which is always valid.
	check := func(field, name string, allowAdaptive bool) {
		if name == "" || valid[name] {
			return
		}
		if allowAdaptive && name == theme.AdaptiveName {
			return
		}
		ps = append(ps, Problem{Field: field, Message: fmt.Sprintf("unknown theme %q", name)})
	}
	check("theme", c.Theme, true)
	check("theme_dark", c.ThemeDark, false)
	check("theme_light", c.ThemeLight, false)
	return ps
}

func (c *Config) sourceProblems(knownTypes []string) []Problem {
	known := map[string]bool{}
	for _, t := range knownTypes {
		known[t] = true
	}
	var ps []Problem
	for i, s := range c.Sources {
		typeField := fmt.Sprintf("sources[%d].type", i)
		switch {
		case s.Type == "":
			ps = append(ps, Problem{Field: typeField, Message: "missing type"})
		case !known[s.Type]:
			ps = append(ps, Problem{Field: typeField, Message: fmt.Sprintf("unknown type %q", s.Type)})
		}
		// Both known source types read a file; an empty path is never defaulted
		// (the builtin sets ~/.ssh/config explicitly) and would silently
		// contribute nothing. The schema requires it, so the validator must too.
		if s.Path == "" {
			ps = append(ps, Problem{Field: fmt.Sprintf("sources[%d].path", i), Message: "missing path"})
		}
	}
	return ps
}

func (c *Config) connectionProblems() []Problem {
	var ps []Problem
	for name, conn := range c.Connections {
		field := "connections." + name + ".command"
		if conn.Command == "" {
			ps = append(ps, Problem{Field: field, Message: "command is empty"})
			continue
		}
		// Match connect.render's parser so a template that validates here also
		// renders there.
		if _, err := template.New(name).Option("missingkey=zero").Parse(conn.Command); err != nil {
			ps = append(ps, Problem{Field: field, Message: "invalid template: " + err.Error()})
		}
	}
	return ps
}

func (c *Config) connectionOrderProblems() []Problem {
	var ps []Problem
	for i, name := range c.ConnectionOrder {
		if _, ok := c.Connections[name]; !ok {
			ps = append(ps, Problem{
				Field:   fmt.Sprintf("connection_order[%d]", i),
				Message: fmt.Sprintf("no connection named %q", name),
			})
		}
	}
	return ps
}
