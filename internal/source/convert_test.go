package source

import "testing"

func TestStringify(t *testing.T) {
	cases := []struct {
		name string
		in   any
		want string
	}{
		{"nil", nil, ""},
		{"string", "hello", "hello"},
		{"bool true", true, "true"},
		{"bool false", false, "false"},
		{"float with integer value", float64(42), "42"},
		{"float with fraction", 3.5, "3.5"},
		{"int via default branch", 7, "7"},
		{"string list", []any{"edge", "public"}, "edge, public"},
		{"number list", []any{float64(1), float64(2)}, "1, 2"},
		{"nested list", []any{[]any{"a", "b"}, "c"}, "a, b, c"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := stringify(tc.in); got != tc.want {
				t.Errorf("stringify(%v) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}
