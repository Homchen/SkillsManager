//go:build windows

package priv

import (
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"strings"
)

const taskDescription = "SkillsManager 以后以管理员身份启动"

// EnsureElevatedLaunchTask registers the demand-start task that relaunches
// this executable at highest privileges. The caller must already be elevated.
//
// The Task Scheduler COM API is used directly. Shelling out to PowerShell's
// ScheduledTasks module stalls the settings toggle for about a second.
func EnsureElevatedLaunchTask() error {
	if !IsElevated() {
		return errorsNewAdminRequired()
	}
	spec, err := currentExecTaskSpec()
	if err != nil {
		return fmt.Errorf("无法记住管理员启动：%w", err)
	}
	if err := registerExecTask(elevatedTaskFolderName(), ElevatedTaskName, spec); err != nil {
		return fmt.Errorf("无法记住管理员启动：%w", explainCOM(err))
	}
	return nil
}

// RemoveElevatedLaunchTask deletes the demand-start task. A missing task is success.
func RemoveElevatedLaunchTask() error {
	if err := deleteExecTask(elevatedTaskFolderName(), ElevatedTaskName); err != nil {
		return fmt.Errorf("无法取消管理员启动：%w", explainCOM(err))
	}
	return nil
}

// TaskPointsAtCurrentExe reports whether the saved task still launches this executable.
func TaskPointsAtCurrentExe() bool {
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	execute, args, err := readExecTask(elevatedTaskFolderName(), ElevatedTaskName)
	if err != nil {
		return false
	}
	return taskActionMatches(execute, args, exe)
}

// TryStartElevatedLaunchTask starts the saved task when it still points at this
// executable. A missing or outdated task returns an error so the caller can fall
// back to a single consent prompt.
func TryStartElevatedLaunchTask() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	execute, args, err := readExecTask(elevatedTaskFolderName(), ElevatedTaskName)
	if err != nil {
		return explainCOM(err)
	}
	if !taskActionMatches(execute, args, exe) {
		return errTaskNotReady
	}
	if err := runExecTask(elevatedTaskFolderName(), ElevatedTaskName); err != nil {
		return explainCOM(err)
	}
	return nil
}

func currentExecTaskSpec() (execTaskSpec, error) {
	exe, err := os.Executable()
	if err != nil {
		return execTaskSpec{}, err
	}
	u, err := user.Current()
	if err != nil {
		return execTaskSpec{}, err
	}
	userID := strings.TrimSpace(u.Username)
	if userID == "" {
		return execTaskSpec{}, fmt.Errorf("无法确定当前用户")
	}
	return execTaskSpec{
		execute:     exe,
		arguments:   TaskLaunchArg,
		workDir:     filepath.Dir(exe),
		userID:      userID,
		description: taskDescription,
		runLevel:    taskRunLevelHighest,
	}, nil
}

func elevatedTaskFolderName() string {
	return strings.Trim(ElevatedTaskPath, `\`)
}

func errorsNewAdminRequired() error {
	return fmt.Errorf("需要管理员权限才能记住以管理员身份启动")
}
