package priv

import (
	"path/filepath"
	"strings"
)

// taskActionMatches reports whether a saved exec action still launches exe
// with the elevated-task sentinel argument.
func taskActionMatches(execute, args, exe string) bool {
	execute = strings.TrimSpace(strings.Trim(execute, `"`))
	exe = strings.TrimSpace(strings.Trim(exe, `"`))
	if execute == "" || exe == "" {
		return false
	}
	if !strings.EqualFold(filepath.Clean(execute), filepath.Clean(exe)) {
		return false
	}
	return strings.Contains(strings.ToLower(args), strings.ToLower(TaskLaunchArg))
}
