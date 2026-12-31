package main

import (
	"regexp"
	"strings"
	"testing"
)

var ansi = regexp.MustCompile(`\x1b\[[0-9;]*[A-Za-z]`)

func TestRenderSize(t *testing.T) {
	for _, size := range [][2]int{{40, 20}, {80, 40}, {200, 80}, {40, 80}, {200, 20}} {
		for _, at := range []float64{0, 0.5, 1.5, bloomTime, 7.3} {
			for color := range palettes {
				got := ansi.ReplaceAllString(Render(Options{size[0], size[1], color}, at), "")
				lines := strings.Split(got, "\n")
				if len(lines) != size[1] {
					t.Fatalf("%v t=%v: %d lines", size, at, len(lines))
				}
				for i, l := range lines {
					if len(l) != size[0] {
						t.Fatalf("%v t=%v: line %d has %d columns", size, at, i, len(l))
					}
				}
			}
		}
	}
}

func TestRenderMotion(t *testing.T) {
	o := Options{80, 40, "pink"}
	a := Render(o, 4)
	if a != Render(o, 4) {
		t.Error("same input gave different frames")
	}
	if a == Render(o, 4.5) {
		t.Error("the flower does not move")
	}
	ink := len(strings.Join(strings.Fields(ansi.ReplaceAllString(a, "")), ""))
	if ink < 80*40/5 {
		t.Errorf("only %d drawn cells", ink)
	}
}

// The head must never be cut off by the frame while it sways.
func TestRenderStaysInside(t *testing.T) {
	for _, size := range [][2]int{{40, 20}, {40, 80}, {80, 40}, {200, 80}} {
		for at := bloomTime; at < bloomTime+9; at += 0.1 {
			lines := strings.Split(ansi.ReplaceAllString(Render(Options{size[0], size[1], "red"}, at), ""), "\n")
			if strings.TrimSpace(lines[0]) != "" {
				t.Fatalf("%v t=%.1f: touches the top", size, at)
			}
			for _, l := range lines {
				if l[0] != ' ' || l[len(l)-1] != ' ' {
					t.Fatalf("%v t=%.1f: touches a side", size, at)
				}
			}
		}
	}
}

func BenchmarkRender(b *testing.B) {
	for b.Loop() {
		Render(Options{200, 80, "pink"}, 4)
	}
}
