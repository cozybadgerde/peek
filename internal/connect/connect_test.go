package connect_test

import (
	"io"
	"reflect"
	"runtime"
	"testing"

	"github.com/cozybadgerde/peek/internal/config"
	"github.com/cozybadgerde/peek/internal/connect"
	"github.com/cozybadgerde/peek/internal/inventory"
)

// server builds a merged Server through the public inventory API. The label is
// derived from the fields (host/ip/url), so callers just pass the fields.
func server(fields map[string]string) *inventory.Server {
	inv := inventory.New()
	inv.Add(inventory.Record{Fields: fields}, "test", 10)
	return inv.Servers()[0]
}

// presets is a representative set: ssh/mosh need a host, web needs a url and
// opens in the browser.
var presets = map[string]config.Connection{
	"ssh":  {Command: "ssh {{if .user}}{{.user}}@{{end}}{{.host}}", When: "host"},
	"web":  {Command: "{{.url}}", When: "url", Browser: true},
	"mosh": {Command: "mosh {{.host}}", When: "host"},
}

func names(ms []connect.Method) []string {
	out := make([]string, len(ms))
	for i, m := range ms {
		out[i] = m.Name
	}
	return out
}

func TestAvailableOrdersConfiguredThenAlphabetical(t *testing.T) {
	s := server(map[string]string{"host": "10.0.0.4", "url": "https://x"})
	got := names(connect.Available(s, presets, []string{"web"}))
	// web leads connection_order; the rest follow alphabetically.
	want := []string{"web", "mosh", "ssh"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("order = %v, want %v", got, want)
	}
}

func TestAvailableWhenGatingExcludesInapplicable(t *testing.T) {
	s := server(map[string]string{"host": "10.0.0.4"}) // no url
	got := names(connect.Available(s, presets, []string{"ssh", "web"}))
	// web requires url and is dropped; ssh (ordered) then mosh (alphabetical).
	want := []string{"ssh", "mosh"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestAvailableDeduplicates(t *testing.T) {
	s := server(map[string]string{"host": "10.0.0.4"})
	got := names(connect.Available(s, presets, []string{"ssh", "ssh", "mosh"}))
	// ssh appears once despite the repeated order entry and the alpha pass.
	want := []string{"ssh", "mosh"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestAvailableSkipsEmptyRender(t *testing.T) {
	conns := map[string]config.Connection{
		"empty": {Command: "{{.nope}}"}, // missingkey=zero renders "" -> dropped
		"ssh":   {Command: "ssh {{.host}}", When: "host"},
	}
	s := server(map[string]string{"host": "10.0.0.4"})
	got := names(connect.Available(s, conns, []string{"empty", "ssh"}))
	if want := []string{"ssh"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestAvailableRendersCommandAndBrowserFlag(t *testing.T) {
	cases := []struct {
		name        string
		fields      map[string]string
		preset      string
		wantCmd     string
		wantBrowser bool
	}{
		{"ssh with user", map[string]string{"host": "10.0.0.4", "user": "deploy"}, "ssh", "ssh deploy@10.0.0.4", false},
		{"ssh without user", map[string]string{"host": "10.0.0.4"}, "ssh", "ssh 10.0.0.4", false},
		{"web is a browser method", map[string]string{"url": "https://grafana"}, "web", "https://grafana", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// The requested preset leads connection_order, so it renders first.
			ms := connect.Available(server(tc.fields), presets, []string{tc.preset})
			if len(ms) == 0 || ms[0].Name != tc.preset {
				t.Fatalf("%q should be the default method, got %v", tc.preset, names(ms))
			}
			if m := ms[0]; m.Command != tc.wantCmd || m.Browser != tc.wantBrowser {
				t.Errorf("method = {cmd:%q browser:%v}, want {cmd:%q browser:%v}",
					m.Command, m.Browser, tc.wantCmd, tc.wantBrowser)
			}
		})
	}
}

func TestAvailableDropsTerminalMethodWithTaintedValue(t *testing.T) {
	// A host carrying shell metacharacters would inject into `sh -c`; every
	// terminal method that interpolates it is dropped.
	s := server(map[string]string{"host": "web&$01"})
	got := names(connect.Available(s, presets, []string{"ssh", "mosh"}))
	if len(got) != 0 {
		t.Fatalf("tainted host should offer no terminal method, got %v", got)
	}
}

func TestAvailableFailsClosedAcrossShellBoundFields(t *testing.T) {
	// The host is clean but the user is tainted; the ssh method is dropped even
	// though it is the user, not the host, that is unsafe (fixed-set, fail-closed).
	s := server(map[string]string{"host": "10.0.0.4", "user": "deploy;rm -rf /"})
	got := names(connect.Available(s, presets, []string{"ssh"}))
	if len(got) != 0 {
		t.Fatalf("tainted user should drop ssh, got %v", got)
	}
}

func TestAvailableBrowserMethodAllowsURLMetacharacters(t *testing.T) {
	// A browser method runs no shell, so a URL's query/fragment characters are
	// not a shell risk and must not cause the method to be dropped.
	const url = "https://grafana.example.com/d/abc?var=a&b=c#panel"
	s := server(map[string]string{"url": url})
	ms := connect.Available(s, presets, []string{"web"})
	if len(ms) != 1 || ms[0].Name != "web" {
		t.Fatalf("web should be offered for a URL with metacharacters, got %v", names(ms))
	}
	if ms[0].Command != url {
		t.Errorf("command = %q, want %q", ms[0].Command, url)
	}
}

func TestMethodCmdTerminalUsesShell(t *testing.T) {
	c := connect.Method{Name: "ssh", Command: "ssh host"}.Cmd()
	want := []string{"sh", "-c", "ssh host"}
	if runtime.GOOS == "windows" {
		want = []string{"cmd", "/c", "ssh host"}
	}
	if !reflect.DeepEqual(c.Args, want) {
		t.Errorf("args = %v, want %v", c.Args, want)
	}
}

func TestMethodCmdBrowserUsesOpener(t *testing.T) {
	const url = "https://x"
	c := connect.Method{Name: "web", Command: url, Browser: true}.Cmd()

	var opener string
	switch runtime.GOOS {
	case "darwin":
		opener = "open"
	case "windows":
		opener = "rundll32"
	default:
		opener = "xdg-open"
	}
	if c.Args[0] != opener {
		t.Errorf("opener = %q, want %q", c.Args[0], opener)
	}
	if c.Args[len(c.Args)-1] != url {
		t.Errorf("url not passed as final arg: %v", c.Args)
	}
	// The opener runs while the alt-screen TUI is up, so its output must be
	// discarded rather than inherited (which would corrupt the rendered UI).
	if c.Stdout != io.Discard || c.Stderr != io.Discard {
		t.Errorf("browser opener output not discarded: stdout=%v stderr=%v", c.Stdout, c.Stderr)
	}
}
