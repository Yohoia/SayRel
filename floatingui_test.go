package main

import (
	"testing"

	"github.com/egoist/mygo"
)

func TestLastRunes(t *testing.T) {
	if got := lastRunes("hello", 3); got != "llo" {
		t.Fatalf("lastRunes(hello, 3) = %q, want llo", got)
	}
	if got := lastRunes("hello", 10); got != "hello" {
		t.Fatalf("lastRunes(hello, 10) = %q, want hello", got)
	}
	if got := lastRunes("你好世界", 2); got != "世界" {
		t.Fatalf("lastRunes(multibyte, 2) = %q, want 世界", got)
	}
}

func TestFloatingBarBounds(t *testing.T) {
	area := mygo.Rectangle{X: 0, Y: 0, Width: 1440, Height: 900}
	x, y, w, h := floatingBarBounds(area, true)
	if x != 345 || y != 400 || w != 750 || h != 500 {
		t.Fatalf("expanded = (%d,%d,%d,%d), want (345,400,750,500)", x, y, w, h)
	}
	x, y, w, h = floatingBarBounds(area, false)
	if x != 0 || y != 0 || w != 1 || h != 1 {
		t.Fatalf("collapsed = (%d,%d,%d,%d), want (0,0,1,1)", x, y, w, h)
	}
}

func TestFloatingBarBoundsFloorsCenter(t *testing.T) {
	area := mygo.Rectangle{X: 10, Y: 20, Width: 701, Height: 900}
	x, y, _, _ := floatingBarBounds(area, true)
	if x != -15 {
		t.Fatalf("centerX = %d, want -15 (floor of -14.5)", x)
	}
	if y != 420 {
		t.Fatalf("bottomY = %d, want 420", y)
	}
}
