package priv

import (
	"path/filepath"
	"testing"
)

func TestTaskActionMatches(t *testing.T) {
	exe := filepath.Join("Tools", "SkillsManager.exe")
	if !taskActionMatches(exe, TaskLaunchArg, exe) {
		t.Fatal("same path and sentinel should match")
	}
	quoted := `"` + exe + `"`
	if !taskActionMatches(quoted, "prefix "+TaskLaunchArg+" suffix", exe) {
		t.Fatal("quoted path and surrounded sentinel should match")
	}
	if taskActionMatches(exe, "", exe) {
		t.Fatal("missing sentinel must not match")
	}
	other := filepath.Join("Tools", "Other.exe")
	if taskActionMatches(other, TaskLaunchArg, exe) {
		t.Fatal("different executable must not match")
	}
	if taskActionMatches("", TaskLaunchArg, exe) {
		t.Fatal("empty executable must not match")
	}
}
