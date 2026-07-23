package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

// EnableShellCompletion wires up a (hidden) `completion <shell>` command from
// cli/v3. This checks the command is reachable and emits a peek-specific bash
// script through the tree.
func TestCompletionCommand(t *testing.T) {
	var buf bytes.Buffer
	cmd := newRootCommand()
	cmd.Writer = &buf

	if err := cmd.Run(context.Background(), []string{"peek", "completion", "bash"}); err != nil {
		t.Fatalf("run completion bash: %v", err)
	}

	out := buf.String()
	if !strings.Contains(out, "complete -") || !strings.Contains(out, "peek") {
		t.Errorf("bash completion script looks wrong:\n%s", out)
	}
}
