package priv

// ElevatingArg is prepended when relaunching via runas so a failed elevation
// attempt (still unelevated, but with the sentinel) does not loop forever.
const ElevatingArg = "--skillsmanager-elevating"

// TaskLaunchArg marks a process started by the per-user elevated launch task.
// If that process is still unelevated, sticky launch must stop instead of
// starting the task again.
const TaskLaunchArg = "--skillsmanager-elevated-task"

// ElevatedTaskPath and ElevatedTaskName identify the demand-start task that
// relaunches this executable with highest privileges.
const (
	ElevatedTaskPath = `\SkillsManager\`
	ElevatedTaskName = `LaunchElevated`
)

// ElevateDecision is retained for tests documenting the on-demand elevation flow.
type ElevateDecision int

const (
	ElevateContinue ElevateDecision = iota
	ElevateRelaunch
	ElevateExit
)

// HasArg reports whether want is present as a whole argument.
func HasArg(args []string, want string) bool {
	for _, a := range args {
		if a == want {
			return true
		}
	}
	return false
}

// StickyLaunch is how a process should honor the remembered administrator start.
type StickyLaunch int

const (
	// StickyRunGUI opens the window. An elevated process also refreshes the launch task.
	StickyRunGUI StickyLaunch = iota
	// StickyStartTask starts the remembered task and exits before showing a window.
	StickyStartTask
	// StickyRequestUAC falls back to one consent prompt when the task is missing.
	StickyRequestUAC
	// StickyForget clears the remembered choice and opens unelevated.
	// Used when a launch came back from UAC or the task without elevation.
	StickyForget
)

// DecideStickyLaunch chooses the startup path for the remembered administrator option.
// enabled is the saved choice. elevated is the current process token.
// fromTask and fromUAC mean this process was started by the task or by runas.
// taskReady means the task exists and still points at this executable.
func DecideStickyLaunch(enabled, elevated, fromTask, fromUAC, taskReady bool) StickyLaunch {
	if !enabled || elevated {
		return StickyRunGUI
	}
	if fromTask || fromUAC {
		return StickyForget
	}
	if taskReady {
		return StickyStartTask
	}
	return StickyRequestUAC
}

// DecideRequestElevate maps elevation state + sentinel arg for on-demand UAC.
// Unlike the old startup path, unelevated processes without a sentinel relaunch
// only when the user explicitly requests elevation.
func DecideRequestElevate(elevated, hasElevatingArg bool) ElevateDecision {
	if elevated {
		return ElevateContinue
	}
	if hasElevatingArg {
		return ElevateExit
	}
	return ElevateRelaunch
}
