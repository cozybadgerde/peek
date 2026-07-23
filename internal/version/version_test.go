package version_test

import (
	"testing"

	"github.com/cozybadgerde/peek/internal/version"
)

func TestInfo(t *testing.T) {
	tests := []struct {
		name    string
		version string
		want    string
	}{
		{name: "default dev build", version: "dev", want: "peek dev"},
		{name: "tagged release", version: "1.0.0", want: "peek 1.0.0"},
		{name: "v-prefixed tag", version: "v2.3.4", want: "peek v2.3.4"},
		{name: "empty version", version: "", want: "peek "},
	}

	orig := version.Version
	t.Cleanup(func() { version.Version = orig })

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			version.Version = tc.version
			if got := version.Info(); got != tc.want {
				t.Errorf("Info() = %q, want %q", got, tc.want)
			}
		})
	}
}
