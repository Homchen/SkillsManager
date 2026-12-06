package priv

import (
	"errors"
	"syscall"
	"testing"
)

func TestIsElevationDenied(t *testing.T) {
	if IsElevationDenied(nil) {
		t.Fatal("nil is not a denial")
	}
	if !IsElevationDenied(syscall.Errno(1223)) {
		t.Fatal("ERROR_CANCELLED is a denial")
	}
	if !IsElevationDenied(errors.New("提权失败：用户取消了 UAC，或以管理员身份启动失败")) {
		t.Fatal("sentinel failure is a denial")
	}
	if IsElevationDenied(errors.New("无法创建计划任务")) {
		t.Fatal("other failures stay remembered")
	}
}
