package theme

import (
	"strings"
	"testing"
)

// TestThemesComplete loads every embedded theme and checks it parses and
// defines all keys, so Default()/Load can never ship a broken builtin.
func TestThemesComplete(t *testing.T) {
	names := List()
	if len(names) == 0 {
		t.Fatal("no themes embedded")
	}
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			th, err := Load(name)
			if err != nil {
				t.Fatalf("load %q: %v", name, err)
			}
			if th.Name != name {
				t.Errorf("Name = %q, want %q", th.Name, name)
			}
			for _, v := range []string{th.Title, th.Border, th.ListItem, th.ListItemSelectedBg, th.ConnectCommand} {
				if !strings.HasPrefix(v, "#") {
					t.Errorf("color %q is not a hex value", v)
				}
			}
		})
	}
}

func TestDefaultIsMocha(t *testing.T) {
	if Default().Name != DefaultName || DefaultName != "catppuccin-mocha" {
		t.Errorf("default = %q, want catppuccin-mocha", Default().Name)
	}
}

func TestResolveEmptyUsesDefault(t *testing.T) {
	th, err := Resolve("")
	if err != nil {
		t.Fatal(err)
	}
	if th.Name != DefaultName {
		t.Errorf("Resolve(\"\") = %q, want default", th.Name)
	}
}

func TestResolveUnknownErrors(t *testing.T) {
	_, err := Resolve("nope")
	if err == nil {
		t.Fatal("expected error for unknown theme")
	}
	// The error should name an available theme so the user can recover.
	if !strings.Contains(err.Error(), "catppuccin-mocha") {
		t.Errorf("error should list available themes: %v", err)
	}
}

func TestChoiceResolve(t *testing.T) {
	tests := []struct {
		name   string
		choice Choice
		isDark bool
		want   string
	}{
		{"fixed name ignores isDark", Choice{Name: "dracula"}, false, "dracula"},
		{"empty name is default", Choice{}, false, DefaultName},
		{"adaptive dark member", Choice{Name: AdaptiveName, Dark: "dracula", Light: "catppuccin-latte"}, true, "dracula"},
		{"adaptive light member", Choice{Name: AdaptiveName, Dark: "dracula", Light: "catppuccin-latte"}, false, "catppuccin-latte"},
		{"adaptive empty dark default", Choice{Name: AdaptiveName}, true, DefaultName},
		{"adaptive empty light default", Choice{Name: AdaptiveName}, false, DefaultLightName},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			th, err := tt.choice.Resolve(tt.isDark)
			if err != nil {
				t.Fatalf("Resolve: %v", err)
			}
			if th.Name != tt.want {
				t.Errorf("Resolve = %q, want %q", th.Name, tt.want)
			}
		})
	}
}

func TestChoiceResolveUnknownMemberErrors(t *testing.T) {
	_, err := Choice{Name: AdaptiveName, Dark: "nope"}.Resolve(true)
	if err == nil {
		t.Fatal("expected error for unknown adaptive member")
	}
}
