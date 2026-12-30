package main

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
)

// WindowRect menyimpan koordinat dan ukuran jendela aplikasi.
type WindowRect struct {
	X int
	Y int
	W int
	H int
}

// ComputeCenteredWindow menghitung posisi dan ukuran jendela yang terpusat di dalam area kerja layar.
func ComputeCenteredWindow(workLeft, workTop, workRight, workBottom, desiredW, desiredH int) WindowRect {
	workW := workRight - workLeft
	workH := workBottom - workTop
	if workW <= 0 || workH <= 0 {
		workLeft = 0
		workTop = 0
		workW = 1920
		workH = 1040
	}

	maxW := workW - 40
	if workW < 640 || maxW <= 0 {
		maxW = workW
	}
	maxH := workH - 40
	if workH < 480 || maxH <= 0 {
		maxH = workH
	}

	w := desiredW
	if w <= 0 || w > maxW {
		w = maxW
	}
	h := desiredH
	if h <= 0 || h > maxH {
		h = maxH
	}

	x := workLeft + (workW-w)/2
	y := workTop + (workH-h)/2
	return WindowRect{X: x, Y: y, W: w, H: h}
}

// ScaleRectToDIP mengonversi koordinat/ukuran piksel fisik ke DIP (96 DPI) untuk flag Chromium.
func ScaleRectToDIP(r WindowRect, dpi int) WindowRect {
	if dpi <= 0 {
		dpi = 96
	}
	scale := float64(dpi) / 96.0
	return WindowRect{
		X: int(math.Round(float64(r.X) / scale)),
		Y: int(math.Round(float64(r.Y) / scale)),
		W: int(math.Round(float64(r.W) / scale)),
		H: int(math.Round(float64(r.H) / scale)),
	}
}

// ResetBrowserWindowPlacement menghapus posisi jendela tersimpan di profil Edge/Chrome
// agar flag posisi tengah saat aplikasi dimulai tidak tertimpa posisi lama.
func ResetBrowserWindowPlacement(prefsPath string) error {
	raw, err := os.ReadFile(prefsPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	var root map[string]any
	if err := json.Unmarshal(raw, &root); err != nil {
		// File preferences rusak/bukan JSON valid: biarkan tanpa menghentikan peluncuran.
		return nil
	}
	browserVal, ok := root["browser"]
	if !ok {
		return nil
	}
	browserMap, ok := browserVal.(map[string]any)
	if !ok {
		return nil
	}

	_, hasPlacement := browserMap["window_placement"]
	_, hasAppPlacement := browserMap["app_window_placement"]
	if !hasPlacement && !hasAppPlacement {
		return nil
	}
	delete(browserMap, "window_placement")
	delete(browserMap, "app_window_placement")

	updated, err := json.Marshal(root)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(prefsPath), 0o755); err != nil {
		return err
	}
	tmp := prefsPath + ".tmp"
	if err := os.WriteFile(tmp, updated, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, prefsPath); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}
