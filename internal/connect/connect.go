// Package connect turns a server plus the configured connection presets into
// concrete, runnable commands. Every connection is a Go-template'd command;
// "browser" presets are handed to the OS default opener instead of the
// terminal.
package connect

import (
	"bytes"
	"io"
	"os/exec"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"text/template"

	"github.com/cozybadgerde/peek/internal/config"
	"github.com/cozybadgerde/peek/internal/inventory"
)

// shellSafe matches values safe to interpolate into a shell command: the
// character set of hostnames, IPs, usernames, and ports. Anything else — shell
// metacharacters, whitespace, quotes — is rejected so a tainted inventory value
// cannot break out of its position in `sh -c` (or `cmd /c`).
var shellSafe = regexp.MustCompile(`^[A-Za-z0-9._:-]*$`)

// shellBoundFields are the fields a terminal connection command interpolates
// into the shell. Browser methods are exempt: the OS opener receives the
// rendered value as a single argv argument, never through a shell, so a URL's
// `?`, `&`, and `#` are harmless there.
var shellBoundFields = []string{
	inventory.FieldAddress, inventory.FieldHost, inventory.FieldIP,
	inventory.FieldUser, inventory.FieldPort,
}

// safeForShell reports whether every shell-bound field value is safe to render
// into a terminal command. It fails closed: an unsafe value drops the method.
func safeForShell(vars map[string]string) bool {
	for _, f := range shellBoundFields {
		if !shellSafe.MatchString(vars[f]) {
			return false
		}
	}
	return true
}

// Method is a connection ready to run against a specific server.
type Method struct {
	Name    string
	Command string // fully rendered command line
	Browser bool
}

// Available returns the connection methods applicable to the server, ordered
// with the configured connection_order presets first (so the first element is
// the default fired on Enter), then any remaining presets alphabetically. A
// preset applies only if its `when` field is present on the server and its
// command renders to non-empty text.
func Available(s *inventory.Server, conns map[string]config.Connection, order []string) []Method {
	vars := s.Vars()
	var out []Method
	seen := map[string]bool{}

	add := func(name string) {
		if seen[name] {
			return
		}
		c, ok := conns[name]
		if !ok {
			return
		}
		if c.When != "" && vars[c.When] == "" {
			return
		}
		// A terminal command runs through a shell, so a tainted connection value
		// could inject. Drop the method rather than build an unsafe command; a
		// browser method runs no shell and is exempt.
		if !c.Browser && !safeForShell(vars) {
			return
		}
		rendered, err := render(c.Command, vars)
		if err != nil || strings.TrimSpace(rendered) == "" {
			return
		}
		seen[name] = true
		out = append(out, Method{Name: name, Command: rendered, Browser: c.Browser})
	}

	for _, name := range order {
		add(name)
	}
	rest := make([]string, 0, len(conns))
	for n := range conns {
		rest = append(rest, n)
	}
	sort.Strings(rest)
	for _, n := range rest {
		add(n)
	}
	return out
}

func render(tmpl string, vars map[string]string) (string, error) {
	t, err := template.New("conn").Option("missingkey=zero").Parse(tmpl)
	if err != nil {
		return "", err
	}
	var b bytes.Buffer
	if err := t.Execute(&b, vars); err != nil {
		return "", err
	}
	return b.String(), nil
}

// Cmd builds the executable command for this method. Terminal commands run
// through the shell so quoting and flags behave as written (and ssh gets a
// tty); browser methods invoke the platform's default opener.
func (m Method) Cmd() *exec.Cmd {
	if m.Browser {
		cmd := browserCommand(m.Command)
		// The opener is fire-and-forget and runs while the alt-screen TUI is
		// still up; its stdout/stderr (xdg-open in particular is chatty) would
		// otherwise corrupt the rendered UI. Only the launch error matters.
		cmd.Stdout = io.Discard
		cmd.Stderr = io.Discard
		return cmd
	}
	if runtime.GOOS == "windows" {
		return userCommand("cmd", "/c", m.Command)
	}
	return userCommand("sh", "-c", m.Command)
}

// browserCommand builds the platform's default-opener invocation for a rendered
// browser command (typically a URL), passed as a single argv argument.
func browserCommand(target string) *exec.Cmd {
	switch runtime.GOOS {
	case "darwin":
		return userCommand("open", target)
	case "windows":
		return userCommand("rundll32", "url.dll,FileProtocolHandler", target)
	default:
		return userCommand("xdg-open", target)
	}
}

// userCommand builds the exec.Cmd for a connection method. peek runs the
// user-configured command by design, so gosec's G204 is expected and accepted
// here once, rather than at every call site.
func userCommand(name string, args ...string) *exec.Cmd {
	// #nosec G204 -- runs the user-configured connection command by design.
	return exec.Command(name, args...) //nolint:noctx // interactive command run to completion; no cancellation context to thread
}
