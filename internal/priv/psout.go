package priv

import (
	"bytes"
	"unicode/utf16"
	"unicode/utf8"
)

// decodePowerShellOutput accepts UTF-8, UTF-8 BOM, and UTF-16 LE (with or without BOM).
// Windows PowerShell writes UTF-16 to pipes unless the host forces UTF-8.
func decodePowerShellOutput(b []byte) string {
	if len(b) >= 3 && b[0] == 0xEF && b[1] == 0xBB && b[2] == 0xBF {
		b = b[3:]
	}
	if len(b) >= 2 && b[0] == 0xFF && b[1] == 0xFE {
		return string(utf16.Decode(uint16LE(b[2:])))
	}
	if looksLikeUTF16LE(b) {
		return string(utf16.Decode(uint16LE(b)))
	}
	if !utf8.Valid(b) {
		return string(bytes.ToValidUTF8(b, nil))
	}
	return string(b)
}

func uint16LE(b []byte) []uint16 {
	if len(b)%2 == 1 {
		b = b[:len(b)-1]
	}
	out := make([]uint16, len(b)/2)
	for i := range out {
		out[i] = uint16(b[i*2]) | uint16(b[i*2+1])<<8
	}
	return out
}

func looksLikeUTF16LE(b []byte) bool {
	if len(b) < 4 || len(b)%2 != 0 {
		return false
	}
	zeros := 0
	for i := 1; i < len(b); i += 2 {
		if b[i] == 0 {
			zeros++
		}
	}
	return zeros*2 >= len(b)/2
}
