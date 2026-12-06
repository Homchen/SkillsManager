package priv

import "testing"

func TestDecideStickyLaunch(t *testing.T) {
	cases := []struct {
		name      string
		enabled   bool
		elevated  bool
		fromTask  bool
		fromUAC   bool
		taskReady bool
		want      StickyLaunch
	}{
		{"preference off", false, false, false, false, true, StickyRunGUI},
		{"already elevated refreshes task later", true, true, false, false, false, StickyRunGUI},
		{"task ready starts silently", true, false, false, false, true, StickyStartTask},
		{"task missing asks once", true, false, false, false, false, StickyRequestUAC},
		{"uac came back unelevated forgets", true, false, false, true, true, StickyForget},
		{"task came back unelevated forgets", true, false, true, false, true, StickyForget},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := DecideStickyLaunch(tc.enabled, tc.elevated, tc.fromTask, tc.fromUAC, tc.taskReady)
			if got != tc.want {
				t.Fatalf("DecideStickyLaunch()=%v want %v", got, tc.want)
			}
		})
	}
}

func TestDecideRequestElevate(t *testing.T) {
	cases := []struct {
		name            string
		elevated        bool
		hasElevatingArg bool
		want            ElevateDecision
	}{
		{"already elevated", true, false, ElevateContinue},
		{"elevated with sentinel", true, true, ElevateContinue},
		{"user requested relaunch", false, false, ElevateRelaunch},
		{"tried but still not elevated", false, true, ElevateExit},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := DecideRequestElevate(tc.elevated, tc.hasElevatingArg)
			if got != tc.want {
				t.Fatalf("DecideRequestElevate(%v,%v)=%v want %v", tc.elevated, tc.hasElevatingArg, got, tc.want)
			}
		})
	}
}
