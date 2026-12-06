//go:build windows

package main

import (
	"os"

	"SkillsManager/internal/config"
	"SkillsManager/internal/priv"
)

// consumeStickyElevation honors "以后都用管理员启动" before any window exists.
// It returns true when this process should exit because an elevated instance was started.
func consumeStickyElevation() bool {
	path, err := config.DefaultSettingsPath()
	if err != nil {
		return false
	}
	cfg, err := config.Load(path)
	if err != nil || !cfg.LaunchElevated {
		return false
	}

	elevated := priv.IsElevated()
	fromTask := priv.HasArg(os.Args[1:], priv.TaskLaunchArg)
	fromUAC := priv.HasArg(os.Args[1:], priv.ElevatingArg)
	// A fresh unelevated start tries the task once. TryStart reports a missing
	// or outdated task, and that falls through to a single consent prompt.
	taskReady := !elevated && !fromTask && !fromUAC

	switch priv.DecideStickyLaunch(true, elevated, fromTask, fromUAC, taskReady) {
	case priv.StickyStartTask:
		if err := priv.TryStartElevatedLaunchTask(); err == nil {
			return true
		}
		return requestStickyUAC(path, cfg)
	case priv.StickyRequestUAC:
		return requestStickyUAC(path, cfg)
	case priv.StickyForget:
		forgetLaunchElevated(path, cfg)
		return false
	default:
		if elevated && !priv.TaskPointsAtCurrentExe() {
			_ = priv.EnsureElevatedLaunchTask()
		}
		return false
	}
}

func requestStickyUAC(path string, cfg config.Config) bool {
	if err := priv.RequestElevation(); err != nil {
		if priv.IsElevationDenied(err) {
			forgetLaunchElevated(path, cfg)
		}
		return false
	}
	return true
}

func forgetLaunchElevated(path string, cfg config.Config) {
	cfg.LaunchElevated = false
	_ = cfg.SaveSettingsJSON(path)
}
