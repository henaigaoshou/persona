package modapi

import (
	"context"

	"github.com/nwverse/persona/server/internal/assistantwire"
)

// OwnedScheduleID identifies the underlying scheduled task.
type OwnedScheduleID = assistantwire.ScheduledTaskID

// OwnedScheduleReader is scoped by the host to one manager, loaded module and
// declared schedule slot. Inspect looks up a reverse binding by the owner's
// opaque key. A stale registration must return an error on every call.
type OwnedScheduleReader interface {
	Inspect(context.Context, string) (OwnedSchedule, error)
}

// OwnedSchedule is a live projection. Generation identifies the approved
// task definition. Activation changes when the module is unloaded and reloaded.
type OwnedSchedule struct {
	OwnerKey   string
	TaskID     OwnedScheduleID
	Generation uint64
	Activation uint64
	Enabled    bool
	Approved   bool
}
