//go:build !windows

package priv

import "errors"

// EnsureElevatedLaunchTask is unused outside Windows.
func EnsureElevatedLaunchTask() error {
	return errors.New("仅 Windows 支持以管理员身份启动")
}

// RemoveElevatedLaunchTask is unused outside Windows.
func RemoveElevatedLaunchTask() error { return nil }

// TaskPointsAtCurrentExe is unused outside Windows.
func TaskPointsAtCurrentExe() bool { return false }

// TryStartElevatedLaunchTask is unused outside Windows.
func TryStartElevatedLaunchTask() error {
	return errors.New("仅 Windows 支持以管理员身份启动")
}
