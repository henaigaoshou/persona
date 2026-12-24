//go:build !windows

package machinesexec

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/nwverse/persona/server/internal/proto"
)

func TestScheduledScriptKeepsArgumentsAndDiagnosticsSeparate(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("COLLECTOR_TEST_PRIVATE", "hidden")
	script := proto.ScheduledScript{MachineID: "node", Interpreter: "/bin/sh", Directory: dir, Args: []string{"$HOME; echo ignored"}, Source: `printf '%s' "$1$COLLECTOR_TEST_PRIVATE"
printf diagnostic >&2`, TimeoutSeconds: 5, Output: proto.ScriptJSON}
	got, err := runScheduledScript(t.Context(), "node", script)
	if err != nil || !got.Completed || got.ExitCode == nil || *got.ExitCode != 0 || !got.HadDiagnostics || string(got.Stdout) != script.Args[0] {
		t.Fatalf("stream or environment isolation failed: %v", err)
	}
	script.Output = proto.ScriptExitOnly
	got, err = runScheduledScript(t.Context(), "node", script)
	if err != nil || !got.Completed || len(got.Stdout) != 0 {
		t.Fatal("exit-only result disclosed output")
	}
	if _, err := runScheduledScript(t.Context(), "other", script); err == nil {
		t.Fatal("accepted a different machine")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := runScheduledScript(ctx, "node", script); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled launch: %v", err)
	}
}

func TestScheduledScriptNeverDeliversPartialOrFailedOutput(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	s := proto.ScheduledScript{MachineID: "node", Interpreter: "/bin/sh", Directory: dir, TimeoutSeconds: 5, Output: proto.ScriptJSON}
	s.Source = "printf result; exit 1"
	got, err := runScheduledScript(t.Context(), "node", s)
	if err != nil || got.ExitCode == nil || *got.ExitCode != 1 || len(got.Stdout) != 0 {
		t.Fatal("failed process delivered an artifact")
	}
	s.Source = "printf '%070000d' 0"
	got, err = runScheduledScript(t.Context(), "node", s)
	if err != nil || !got.Overflow || len(got.Stdout) != 0 {
		t.Fatalf("truncated output yielded an artifact: %v", err)
	}
}
