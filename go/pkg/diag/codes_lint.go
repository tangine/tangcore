//ff:type feature=tango type=model
//ff:what lint codes — TGL-NNN, the warning codes of validate.Lint (DIAGNOSTICS.ko.md §린트)
package diag

// Lint diagnostic codes (TGL-NNN), all warnings.
const (
	CodeUnguardedInternalDo = "TGL-001" // do in a tango:Internal body without once
	CodeGateNeverPasses     = "TGL-002" // certainty gate that never passes in (50%, 100%]
	CodeGateAlwaysPasses    = "TGL-003" // certainty gate that always passes in (50%, 100%]
	CodeClockSchedule       = "TGL-004" // time-of-day every schedule, unsupported by gen
	CodePackageDirName      = "TGL-005" // package name differs from the document directory name
	CodeFixedEdge           = "TGL-006"
)
