package priv

import "testing"

func TestDecodePowerShellOutput(t *testing.T) {
	utf8Text := []byte("C:\\Tools\\SkillsManager.exe\r\n")
	if got := decodePowerShellOutput(utf8Text); got != string(utf8Text) {
		t.Fatalf("utf8 got %q", got)
	}

	withBOM := append([]byte{0xEF, 0xBB, 0xBF}, utf8Text...)
	if got := decodePowerShellOutput(withBOM); got != string(utf8Text) {
		t.Fatalf("utf8 bom got %q", got)
	}

	u16 := []byte{0xFF, 0xFE, 'A', 0, ':', 0, '\\', 0}
	if got := decodePowerShellOutput(u16); got != "A:\\" {
		t.Fatalf("utf16 bom got %q", got)
	}
	if got := decodePowerShellOutput([]byte{'B', 0, ':', 0}); got != "B:" {
		t.Fatalf("utf16 raw got %q", got)
	}
}
