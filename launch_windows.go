//go:build windows

package main

import (
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const (
	spiGetWorkArea       = 0x0030
	smCxScreen           = 0
	smCyScreen           = 1
	swRestore            = 9
	swpNoZOrder          = 0x0004
	swpShowWindow        = 0x0040
	wmSetIcon            = 0x0080
	iconSmall            = 0
	iconBig              = 1
	smtoAbortIfHung      = 0x0002
	desiredWindowWidth   = 1320
	desiredWindowHeight  = 860
	windowSearchMaxWait  = 6 * time.Second
	windowSearchInterval = 150 * time.Millisecond
)

var (
	user32                        = syscall.NewLazyDLL("user32.dll")
	shell32                       = syscall.NewLazyDLL("shell32.dll")
	procSetProcessDpiAwarenessCtx = user32.NewProc("SetProcessDpiAwarenessContext")
	procSetProcessDPIAware        = user32.NewProc("SetProcessDPIAware")
	procGetDpiForSystem           = user32.NewProc("GetDpiForSystem")
	procSystemParametersInfoW     = user32.NewProc("SystemParametersInfoW")
	procGetSystemMetrics          = user32.NewProc("GetSystemMetrics")
	procEnumWindows               = user32.NewProc("EnumWindows")
	procIsWindowVisible           = user32.NewProc("IsWindowVisible")
	procGetWindowTextW            = user32.NewProc("GetWindowTextW")
	procGetClassNameW             = user32.NewProc("GetClassNameW")
	procIsIconic                  = user32.NewProc("IsIconic")
	procShowWindow                = user32.NewProc("ShowWindow")
	procSetWindowPos              = user32.NewProc("SetWindowPos")
	procSendMessageTimeoutW       = user32.NewProc("SendMessageTimeoutW")
	procExtractIconExW            = shell32.NewProc("ExtractIconExW")
)

type winRect struct {
	Left   int32
	Top    int32
	Right  int32
	Bottom int32
}

func enableDPIAwareness() {
	// DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 = (DPI_AWARENESS_CONTEXT)-4
	if procSetProcessDpiAwarenessCtx.Find() == nil {
		ctx := ^uintptr(3)
		ret, _, _ := procSetProcessDpiAwarenessCtx.Call(ctx)
		if ret != 0 {
			return
		}
	}
	if procSetProcessDPIAware.Find() == nil {
		_, _, _ = procSetProcessDPIAware.Call()
	}
}

func getSystemDPI() int {
	if procGetDpiForSystem.Find() == nil {
		dpi, _, _ := procGetDpiForSystem.Call()
		if dpi >= 72 && dpi <= 480 {
			return int(dpi)
		}
	}
	return 96
}

func getWorkArea() (left, top, right, bottom int) {
	var rc winRect
	if procSystemParametersInfoW.Find() == nil {
		ret, _, _ := procSystemParametersInfoW.Call(spiGetWorkArea, 0, uintptr(unsafe.Pointer(&rc)), 0)
		if ret != 0 && rc.Right > rc.Left && rc.Bottom > rc.Top {
			return int(rc.Left), int(rc.Top), int(rc.Right), int(rc.Bottom)
		}
	}
	if procGetSystemMetrics.Find() == nil {
		w, _, _ := procGetSystemMetrics.Call(smCxScreen)
		h, _, _ := procGetSystemMetrics.Call(smCyScreen)
		if w > 0 && h > 0 {
			return 0, 0, int(w), int(h)
		}
	}
	return 0, 0, 1920, 1040
}

func findBrowserExe() string {
	candidates := []string{
		filepath.Join(os.Getenv("ProgramFiles(x86)"), "Microsoft", "Edge", "Application", "msedge.exe"),
		filepath.Join(os.Getenv("ProgramFiles"), "Microsoft", "Edge", "Application", "msedge.exe"),
		filepath.Join(os.Getenv("LocalAppData"), "Microsoft", "Edge", "Application", "msedge.exe"),
		filepath.Join(os.Getenv("ProgramFiles"), "Google", "Chrome", "Application", "chrome.exe"),
		filepath.Join(os.Getenv("ProgramFiles(x86)"), "Google", "Chrome", "Application", "chrome.exe"),
		filepath.Join(os.Getenv("LocalAppData"), "Google", "Chrome", "Application", "chrome.exe"),
	}
	for _, p := range candidates {
		if p != "" {
			if info, err := os.Stat(p); err == nil && !info.IsDir() {
				return p
			}
		}
	}
	return ""
}

func findAppWindowHandle() uintptr {
	var found uintptr
	cb := syscall.NewCallback(func(hwnd uintptr, lparam uintptr) uintptr {
		vis, _, _ := procIsWindowVisible.Call(hwnd)
		if vis == 0 {
			return 1
		}
		var titleBuf [256]uint16
		nTitle, _, _ := procGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&titleBuf[0])), uintptr(len(titleBuf)))
		if nTitle == 0 {
			return 1
		}
		title := syscall.UTF16ToString(titleBuf[:nTitle])
		if !strings.Contains(title, "PKP Generator") {
			return 1
		}
		var classBuf [128]uint16
		nClass, _, _ := procGetClassNameW.Call(hwnd, uintptr(unsafe.Pointer(&classBuf[0])), uintptr(len(classBuf)))
		if nClass == 0 {
			return 1
		}
		className := syscall.UTF16ToString(classBuf[:nClass])
		if !strings.Contains(className, "Chrome_WidgetWin") {
			return 1
		}
		found = hwnd
		return 0
	})
	_, _, _ = procEnumWindows.Call(cb, 0)
	return found
}

func applyAppIcons(hwnd uintptr) {
	if procExtractIconExW.Find() != nil || procSendMessageTimeoutW.Find() != nil {
		return
	}
	exePath, err := os.Executable()
	if err != nil || exePath == "" {
		return
	}
	exeUTF16, err := syscall.UTF16PtrFromString(exePath)
	if err != nil {
		return
	}
	var hLarge, hSmall uintptr
	count, _, _ := procExtractIconExW.Call(
		uintptr(unsafe.Pointer(exeUTF16)),
		0,
		uintptr(unsafe.Pointer(&hLarge)),
		uintptr(unsafe.Pointer(&hSmall)),
		1,
	)
	if count == 0 {
		return
	}
	var res uintptr
	if hSmall != 0 {
		_, _, _ = procSendMessageTimeoutW.Call(hwnd, wmSetIcon, iconSmall, hSmall, smtoAbortIfHung, 500, uintptr(unsafe.Pointer(&res)))
	}
	if hLarge != 0 {
		_, _, _ = procSendMessageTimeoutW.Call(hwnd, wmSetIcon, iconBig, hLarge, smtoAbortIfHung, 500, uintptr(unsafe.Pointer(&res)))
	}
}

func enforceCenteredWindowAndIcon(phys WindowRect) {
	deadline := time.Now().Add(windowSearchMaxWait)
	for time.Now().Before(deadline) {
		if hwnd := findAppWindowHandle(); hwnd != 0 {
			if iconic, _, _ := procIsIconic.Call(hwnd); iconic != 0 {
				_, _, _ = procShowWindow.Call(hwnd, swRestore)
			}
			_, _, _ = procSetWindowPos.Call(
				hwnd,
				0,
				uintptr(int32(phys.X)),
				uintptr(int32(phys.Y)),
				uintptr(int32(phys.W)),
				uintptr(int32(phys.H)),
				swpNoZOrder|swpShowWindow,
			)
			applyAppIcons(hwnd)
			return
		}
		time.Sleep(windowSearchInterval)
	}
}

func openAppWindow(url string) {
	enableDPIAwareness()
	dpi := getSystemDPI()
	workL, workT, workR, workB := getWorkArea()
	desiredPhysW := int(math.Round(float64(desiredWindowWidth) * float64(dpi) / 96.0))
	desiredPhysH := int(math.Round(float64(desiredWindowHeight) * float64(dpi) / 96.0))
	phys := ComputeCenteredWindow(workL, workT, workR, workB, desiredPhysW, desiredPhysH)
	dip := ScaleRectToDIP(phys, dpi)

	if browser := findBrowserExe(); browser != "" {
		profileDir := filepath.Join(os.Getenv("LocalAppData"), "PKPGenerator", "browser-profile")
		_ = os.MkdirAll(profileDir, 0o755)
		_ = ResetBrowserWindowPlacement(filepath.Join(profileDir, "Default", "Preferences"))

		cmd := exec.Command(browser,
			"--app="+url,
			fmt.Sprintf("--window-size=%d,%d", dip.W, dip.H),
			fmt.Sprintf("--window-position=%d,%d", dip.X, dip.Y),
			"--user-data-dir="+profileDir,
			"--no-first-run",
			"--no-default-browser-check",
			"--disable-features=Translate",
		)
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		if err := cmd.Start(); err == nil {
			go enforceCenteredWindowAndIcon(phys)
			return
		}
	}
	fallback := exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	fallback.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	_ = fallback.Start()
}
