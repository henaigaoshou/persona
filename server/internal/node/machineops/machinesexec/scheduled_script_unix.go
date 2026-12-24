//go:build !windows

package machinesexec

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/nwverse/persona/server/internal/proto"
)

// runScheduledScript is private until the node transport authenticates the
// manager and negotiates script support. It shares process control with
// machines.exec while keeping diagnostics out of the artifact.
func runScheduledScript(ctx context.Context, machine string, s proto.ScheduledScript) (proto.ScheduledScriptResult, error) {
	var result proto.ScheduledScriptResult
	if !s.Valid() || string(s.MachineID) != machine {
		return result, errors.New("invalid scheduled script target")
	}
	if err := ctx.Err(); err != nil {
		return result, err
	}
	dir, err := filepath.EvalSymlinks(s.Directory)
	if err != nil || dir != s.Directory {
		return result, errors.New("scheduled script directory changed")
	}
	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		return result, errors.New("scheduled script directory unavailable")
	}
	ctx, cancel := context.WithTimeout(ctx, time.Duration(s.TimeoutSeconds)*time.Second)
	defer cancel()
	args := append([]string{"-s", "--"}, s.Args...)
	cmd := exec.CommandContext(ctx, s.Interpreter, args...)
	cmd.Env = []string{"PATH=/usr/bin:/bin", "LC_ALL=C"}
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader(s.Source)
	setProcGroup(cmd)
	cmd.Cancel = func() error { killProcGroup(cmd.Process.Pid); return nil }
	cmd.WaitDelay = time.Second
	output := &limitedWriter{limit: proto.ScriptOutputLimit}
	diagnostic := &limitedWriter{limit: 1}
	cmd.Stdout = io.Discard
	if s.Output == proto.ScriptJSON {
		cmd.Stdout = output
	}
	cmd.Stderr = diagnostic
	if err := cmd.Start(); err != nil {
		return result, errors.New("scheduled script could not start")
	}
	err = cmd.Wait()
	killProcGroup(cmd.Process.Pid)
	if ctx.Err() != nil {
		return result, ctx.Err()
	}
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		return result, errors.New("scheduled script completion unknown")
	}
	result.Completed = true
	code := cmd.ProcessState.ExitCode()
	result.ExitCode = &code
	result.HadDiagnostics = diagnostic.buf.Len() > 0
	result.Overflow = output.truncated
	if code == 0 && !result.Overflow && s.Output == proto.ScriptJSON {
		if !utf8.Valid(output.buf.Bytes()) {
			return proto.ScheduledScriptResult{}, errors.New("invalid scheduled script output encoding")
		}
		result.Stdout = bytes.Clone(output.buf.Bytes())
	}
	return result, nil
}
