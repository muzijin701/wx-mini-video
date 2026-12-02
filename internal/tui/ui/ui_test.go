package ui

import (
	"testing"
)

func TestParseAppearanceAndFallback(t *testing.T) {
	for _, mode := range []AppearanceMode{AppearanceSystem, AppearanceLight, AppearanceDark} {
		if got := ParseAppearance(string(mode)); got != mode {
			t.Fatalf("ParseAppearance(%q) = %q", mode, got)
		}
	}
	for _, raw := range []string{"", "rainbow", " invalid "} {
		if got := ParseAppearance(raw); got != AppearanceSystem {
			t.Fatalf("ParseAppearance(%q) = %q, want system", raw, got)
		}
	}
}

func TestNextAppearanceCycles(t *testing.T) {
	modes := []AppearanceMode{AppearanceSystem, AppearanceLight, AppearanceDark}
	for i, mode := range modes {
		if got := NextAppearance(mode); got != modes[(i+1)%len(modes)] {
			t.Fatalf("NextAppearance(%q) = %q", mode, got)
		}
	}
	if !AppearanceSystem.Valid() || !AppearanceLight.Valid() || !AppearanceDark.Valid() {
		t.Fatal("valid modes rejected")
	}
	if AppearanceMode("nope").Valid() {
		t.Fatal("invalid mode accepted")
	}
}

func TestComputeMetricsBreakpoints(t *testing.T) {
	normal := ComputeMetrics(110, 40)
	if normal.Compact || normal.Narrow || normal.Short {
		t.Fatalf("110x40 should be the normal layout: %#v", normal)
	}
	if normal.ContentLeft != ContentMarginX+ContentPadX {
		t.Fatalf("content left = %d", normal.ContentLeft)
	}
	if normal.ContentWidth != 110-2*(ContentMarginX+ContentPadX) {
		t.Fatalf("content width = %d", normal.ContentWidth)
	}
	compact := ComputeMetrics(70, 40)
	if !compact.Compact || compact.Narrow {
		t.Fatalf("70x40 should be compact: %#v", compact)
	}
	narrow := ComputeMetrics(50, 40)
	if !narrow.Narrow {
		t.Fatalf("50x40 should be narrow: %#v", narrow)
	}
	short := ComputeMetrics(110, 30)
	if !short.Short {
		t.Fatalf("110x30 should be short: %#v", short)
	}
	tiny := ComputeMetrics(10, 10)
	if tiny.ContentWidth < MinContentWidth {
		t.Fatalf("content width should clamp, got %d", tiny.ContentWidth)
	}
}

func TestFitAndTruncateUseDisplayWidth(t *testing.T) {
	if got := Width("图片abc"); got != 7 {
		t.Fatalf("CJK width = %d", got)
	}
	if got := Fit("图片abc", 4); Width(got) != 4 {
		t.Fatalf("Fit produced width %d: %q", Width(got), got)
	}
	if got := Truncate("图片图片图片", 5); Width(got) > 5 {
		t.Fatalf("Truncate overflowed: %q", got)
	}
	if got := Fit("", 6); got != "      " {
		t.Fatalf("Fit empty = %q", got)
	}
	if got := PadRight("a", 3); got != "a  " {
		t.Fatalf("PadRight = %q", got)
	}
}

func TestGradientLineFillsWidth(t *testing.T) {
	p := PaletteFor(true)
	line := GradientLine(10, p, true)
	if line == "" {
		t.Fatal("empty gradient")
	}
	if got := Width(line); got != 10 {
		t.Fatalf("gradient display width = %d", got)
	}
	for _, dark := range []bool{true, false} {
		palette := PaletteFor(dark)
		if palette.Background == "" || palette.Primary == "" || palette.Error == "" {
			t.Fatalf("palette missing tokens (dark=%v)", dark)
		}
	}
}
