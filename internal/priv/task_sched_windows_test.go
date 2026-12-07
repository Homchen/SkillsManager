//go:build windows

package priv

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestTaskServiceConnects(t *testing.T) {
	start := time.Now()
	err := withTaskSession(func(s *schedSession) error {
		root, err := callDispatch(s.svc, "GetFolder", `\`)
		if err != nil {
			return err
		}
		root.Release()
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("task scheduler connect took %s", elapsed)
	}
}

func TestDeleteMissingExecTask(t *testing.T) {
	if err := deleteExecTask("SkillsManagerProbeMissing", "NoSuchLaunchTask"); err != nil {
		t.Fatal(err)
	}
}

func TestRegisterProbeExecTask(t *testing.T) {
	if !IsElevated() {
		t.Skip("registering a highest-privilege task needs an elevated process")
	}
	systemRoot := os.Getenv("SystemRoot")
	if systemRoot == "" {
		systemRoot = `C:\Windows`
	}
	cmd := filepath.Join(systemRoot, "System32", "cmd.exe")
	const (
		folder = "SkillsManagerProbe"
		name   = "LaunchElevatedProbe"
	)
	t.Cleanup(func() {
		if err := deleteExecTask(folder, name); err != nil {
			t.Errorf("cleanup task: %v", err)
		}
		if err := deleteTaskFolder(folder); err != nil {
			t.Errorf("cleanup folder: %v", err)
		}
	})

	userID, err := osUser()
	if err != nil {
		t.Fatal(err)
	}
	spec := execTaskSpec{
		execute:     cmd,
		arguments:   "/c exit " + TaskLaunchArg,
		workDir:     systemRoot,
		userID:      userID,
		description: taskDescription,
		runLevel:    taskRunLevelHighest,
	}

	start := time.Now()
	if err := registerExecTask(folder, name, spec); err != nil {
		t.Fatal(err)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("register took %s", elapsed)
	}
	execute, args, err := readExecTask(folder, name)
	if err != nil {
		t.Fatal(err)
	}
	if !taskActionMatches(execute, args, cmd) {
		t.Fatalf("saved action execute=%q args=%q", execute, args)
	}
	if err := deleteExecTask(folder, name); err != nil {
		t.Fatal(err)
	}
}

func osUser() (string, error) {
	spec, err := currentExecTaskSpec()
	if err != nil {
		return "", err
	}
	return spec.userID, nil
}
