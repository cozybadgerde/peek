package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestCompletionAppearsInHelp(t *testing.T) {
	var buf bytes.Buffer
	cmd := newRootCommand()
	cmd.Writer = &buf

	if err := cmd.Run(context.Background(), []string{"peek", "--help"}); err != nil {
		t.Fatalf("run help: %v", err)
	}
	if !strings.Contains(buf.String(), "completion") {
		t.Errorf("help does not list completion:\n%s", buf.String())
	}
}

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
