package proto

import (
	"path"
	"strings"
	"unicode/utf8"

	"github.com/nwverse/persona/server/internal/wireids"
)

// ScheduledScript is an internal, immutable-by-value description of a POSIX
// shell program. Version one always reads the reviewed source from stdin.
type ScheduledScript struct {
	MachineID      wireids.MachineID `json:"machine_id"`
	Interpreter    string            `json:"interpreter"`
	Source         string            `json:"source"`
	Args           []string          `json:"args,omitempty"`
	Directory      string            `json:"directory"`
	TimeoutSeconds int               `json:"timeout_seconds"`
	Output         string            `json:"output"`
}

const (
	ScriptExitOnly    = "exit_only"
	ScriptJSON        = "json_v1"
	ScriptOutputLimit = 64 << 10
)

// Valid checks the execution envelope on both sides of the node boundary.
// The manager separately checks the owner's decision and dispatch authority.
func (s ScheduledScript) Valid() bool {
	valid := func(v string) bool { return utf8.ValidString(v) && !strings.ContainsRune(v, 0) }
	machine := string(s.MachineID)
	if !valid(machine) || len(machine) > 256 || strings.TrimSpace(machine) == "" || machine != strings.TrimSpace(machine) ||
		s.Interpreter != "/bin/sh" || !valid(s.Source) || len(s.Source) > 64<<10 || strings.TrimSpace(s.Source) == "" ||
		!valid(s.Directory) || len(s.Directory) > 4096 || !path.IsAbs(s.Directory) || path.Clean(s.Directory) != s.Directory ||
		s.TimeoutSeconds < 1 || s.TimeoutSeconds > 120 || len(s.Args) > 32 ||
		(s.Output != ScriptExitOnly && s.Output != ScriptJSON) {
		return false
	}
	total := 0
	for _, arg := range s.Args {
		total += len(arg)
		if !valid(arg) || len(arg) > 4096 || total > 16<<10 {
			return false
		}
	}
	return true
}

// ScheduledScriptResult carries no diagnostic text. A zero-value or partial
// reply can never be mistaken for a confirmed successful execution.
type ScheduledScriptResult struct {
	Completed      bool   `json:"completed"`
	ExitCode       *int   `json:"exit_code"`
	Stdout         []byte `json:"stdout,omitempty"`
	Overflow       bool   `json:"overflow,omitempty"`
	HadDiagnostics bool   `json:"had_diagnostics,omitempty"`
}
