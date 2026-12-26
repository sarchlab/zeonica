package core

import (
	"math"
	"testing"
)

func TestParseImmediate(t *testing.T) {
	for text, want := range map[string]uint32{
		"#5":     5,
		"5":      5,
		"#-5":    0xfffffffb,
		"#0x1f":  0x1f,
		"#0.0":   0,
		"#0.25":  math.Float32bits(0.25),
		"#-1.5":  math.Float32bits(-1.5),
		"#2.0":   math.Float32bits(2),
		"#1.5e3": math.Float32bits(1500),
	} {
		got, err := ParseImmediate(text)
		if err != nil || got != want {
			t.Errorf("ParseImmediate(%q) = %#x, %v, want %#x", text, got, err, want)
		}
	}

	for _, text := range []string{"", "#", "#abc", "#1.2.3"} {
		if got, err := ParseImmediate(text); err == nil {
			t.Errorf("ParseImmediate(%q) = %#x, want an error", text, got)
		}
	}
}
