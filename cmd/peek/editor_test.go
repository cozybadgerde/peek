package main

import (
	"errors"
	"reflect"
	"testing"
)

func TestResolveEditor(t *testing.T) {
	getenv := func(vars map[string]string) func(string) string {
		return func(k string) string { return vars[k] }
	}

	tests := []struct {
		name    string
		vars    map[string]string
		want    string
		wantErr bool
	}{
		{"VISUAL preferred over EDITOR", map[string]string{"VISUAL": "vim", "EDITOR": "nano"}, "vim", false},
		{"EDITOR fallback", map[string]string{"EDITOR": "nano"}, "nano", false},
		{"blank VISUAL falls through", map[string]string{"VISUAL": "   ", "EDITOR": "nano"}, "nano", false},
		{"neither set errors", map[string]string{}, "", true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := resolveEditor(getenv(tc.vars))
			if tc.wantErr {
				if !errors.Is(err, errNoEditor) {
					t.Errorf("err = %v, want errNoEditor", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected err: %v", err)
			}
			if got != tc.want {
				t.Errorf("editor = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestEditorCommand(t *testing.T) {
	const path = "/tmp/peek.toml"
	tests := []struct {
		name     string
		editor   string
		wantName string
		wantArgs []string
	}{
		{"bare editor", "vim", "vim", []string{path}},
		{"editor with flag", "code --wait", "code", []string{"--wait", path}},
		{"editor with several flags", "emacs -nw -Q", "emacs", []string{"-nw", "-Q", path}},
		{"surrounding whitespace", "  nano  ", "nano", []string{path}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			name, args := editorCommand(tc.editor, path)
			if name != tc.wantName {
				t.Errorf("name = %q, want %q", name, tc.wantName)
			}
			if !reflect.DeepEqual(args, tc.wantArgs) {
				t.Errorf("args = %v, want %v", args, tc.wantArgs)
			}
		})
	}
}
