package config

import (
	"embed"
	"fmt"

	"github.com/BurntSushi/toml"
)

// builtinDefault is the name of the zero-config builtin (builtin/default.toml).
const builtinDefault = "default"

//go:embed builtin/*.toml
var builtinFS embed.FS

// builtinBytes returns the raw bytes of an embedded builtin config by name (no
// directory or extension), comments intact. A missing builtin is a build-time
// programming error, not a runtime condition: the files ship inside the binary
// and every one is covered by TestBuiltinsParse. So it panics rather than
// threading an error through Default, normalize, and Scaffold.
func builtinBytes(name string) []byte {
	path := "builtin/" + name + ".toml"
	raw, err := builtinFS.ReadFile(path)
	if err != nil {
		panic(fmt.Sprintf("config: missing builtin %s: %v", path, err))
	}
	return raw
}

// mustParseBuiltin parses an embedded builtin config by name. A malformed
// builtin panics for the same reason as builtinBytes: it is a build-time bug.
func mustParseBuiltin(name string) *Config {
	var cfg Config
	if err := toml.Unmarshal(builtinBytes(name), &cfg); err != nil {
		panic(fmt.Sprintf("config: malformed builtin %s: %v", name, err))
	}
	return &cfg
}
