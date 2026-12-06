package priv

import (
	"errors"
	"strings"
	"syscall"
)

// elevationCancelled is ERROR_CANCELLED, returned when the user dismisses UAC.
const elevationCancelled syscall.Errno = 1223

// IsElevationDenied reports whether err is the user refusing the consent prompt
// or a relaunch that came back without administrator rights.
func IsElevationDenied(err error) bool {
	if err == nil {
		return false
	}
	var errno syscall.Errno
	if errors.As(err, &errno) && errno == elevationCancelled {
		return true
	}
	msg := err.Error()
	return strings.Contains(msg, "取消") || strings.Contains(msg, "提权失败")
}
