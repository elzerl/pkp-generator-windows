package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestComputeCenteredWindow(t *testing.T) {
	cases := []struct {
		name                             string
		left, top, right, bottom, dw, dh int
		want                             WindowRect
	}{
		{
			name: "1920x1080 standard taskbar bottom",
			left: 0, top: 0, right: 1920, bottom: 1040,
			dw: 1320, dh: 860,
			want: WindowRect{X: 300, Y: 90, W: 1320, H: 860},
		},
		{
			name: "1366x768 laptop clamped with margin",
			left: 0, top: 0, right: 1366, bottom: 728,
			dw: 1320, dh: 860,
			want: WindowRect{X: 23, Y: 20, W: 1320, H: 688},
		},
		{
			name: "taskbar on top and left offsets origin",
			left: 60, top: 40, right: 1920, bottom: 1080,
			dw: 1320, dh: 860,
			want: WindowRect{X: 330, Y: 130, W: 1320, H: 860},
		},
		{
			name: "1920x1080 at 125 percent DPI physical desired",
			left: 0, top: 0, right: 1920, bottom: 1030,
			dw: 1650, dh: 1075,
			want: WindowRect{X: 135, Y: 20, W: 1650, H: 990},
		},
		{
			name: "invalid work area uses fallback",
			left: 0, top: 0, right: 0, bottom: 0,
			dw: 1320, dh: 860,
			want: WindowRect{X: 300, Y: 90, W: 1320, H: 860},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ComputeCenteredWindow(tc.left, tc.top, tc.right, tc.bottom, tc.dw, tc.dh)
			if got != tc.want {
				t.Fatalf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestScaleRectToDIP(t *testing.T) {
	phys := WindowRect{X: 135, Y: 20, W: 1650, H: 990}
	dip := ScaleRectToDIP(phys, 120) // 125% scaling
	want := WindowRect{X: 108, Y: 16, W: 1320, H: 792}
	if dip != want {
		t.Fatalf("ScaleRectToDIP(120) = %+v, want %+v", dip, want)
	}
	if got := ScaleRectToDIP(phys, 0); got != phys {
		t.Fatalf("ScaleRectToDIP(0) should fallback to 96 DPI, got %+v", got)
	}
}

func TestResetBrowserWindowPlacement(t *testing.T) {
	dir := t.TempDir()
	prefsPath := filepath.Join(dir, "Default", "Preferences")

	// Missing file is a no-op
	if err := ResetBrowserWindowPlacement(prefsPath); err != nil {
		t.Fatalf("expected nil error for missing file, got %v", err)
	}

	if err := os.MkdirAll(filepath.Dir(prefsPath), 0o755); err != nil {
		t.Fatalf("mkdir failed: %v", err)
	}
	initial := map[string]any{
		"profile": map[string]any{"name": "Default"},
		"browser": map[string]any{
			"window_placement":     map[string]any{"left": 10, "top": 10},
			"app_window_placement": map[string]any{"_app": map[string]any{"left": 50}},
			"show_home_button":     true,
		},
	}
	raw, _ := json.Marshal(initial)
	if err := os.WriteFile(prefsPath, raw, 0o644); err != nil {
		t.Fatalf("write failed: %v", err)
	}

	if err := ResetBrowserWindowPlacement(prefsPath); err != nil {
		t.Fatalf("ResetBrowserWindowPlacement failed: %v", err)
	}

	afterRaw, err := os.ReadFile(prefsPath)
	if err != nil {
		t.Fatalf("read failed: %v", err)
	}
	var after map[string]any
	if err := json.Unmarshal(afterRaw, &after); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	b := after["browser"].(map[string]any)
	if _, ok := b["window_placement"]; ok {
		t.Fatalf("expected window_placement to be removed")
	}
	if _, ok := b["app_window_placement"]; ok {
		t.Fatalf("expected app_window_placement to be removed")
	}
	if b["show_home_button"] != true {
		t.Fatalf("expected unrelated browser key to be preserved")
	}
	if _, ok := after["profile"]; !ok {
		t.Fatalf("expected profile key to be preserved")
	}
}
