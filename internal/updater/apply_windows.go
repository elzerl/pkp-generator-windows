//go:build windows

package updater

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"syscall"

	"pkp-generator/internal/model"
)

// CleanupOldBinary menghapus file backup .old sisa pembaruan sebelumnya secara senyap.
func CleanupOldBinary() {
	if exePath, err := os.Executable(); err == nil {
		_ = os.Remove(exePath + ".old")
	}
}

// ApplyUpdate mengunduh .exe terbaru, memverifikasi SHA-256 & header PE, mengganti binary saat ini, lalu memulai ulang aplikasi.
func ApplyUpdate(ctx context.Context, manifest model.UpdateManifest, outputDir string, triggerShutdown func()) (string, error) {
	_ = outputDir
	exePath, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("gagal membaca lokasi file aplikasi: %w", err)
	}
	newPath := exePath + ".new"
	oldPath := exePath + ".old"

	// Pastikan folder executable dapat ditulisi (mis. bukan folder terproteksi Program Files)
	if testFile, err := os.OpenFile(newPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755); err != nil {
		return "", fmt.Errorf("folder aplikasi tidak dapat diubah otomatis (%v). Silakan gunakan tombol Unduh Setup Installer (.exe)", err)
	} else {
		_ = testFile.Close()
		_ = os.Remove(newPath)
	}

	if _, err := DownloadAndVerify(ctx, manifest.DownloadURL, manifest.SHA256, newPath, true); err != nil {
		return "", err
	}

	_ = os.Remove(oldPath)
	if err := os.Rename(exePath, oldPath); err != nil {
		_ = os.Remove(newPath)
		return "", fmt.Errorf("gagal menyiapkan pembaruan (tidak dapat memindahkan file lama): %w. Silakan gunakan tombol Unduh Setup Installer (.exe)", err)
	}
	if err := os.Rename(newPath, exePath); err != nil {
		// Rollback agar aplikasi tidak rusak
		_ = os.Rename(oldPath, exePath)
		_ = os.Remove(newPath)
		return "", fmt.Errorf("gagal memasang file pembaruan (dibatalkan otomatis): %w", err)
	}

	// Mulai ulang executable baru setelah proses lama selesai keluar
	restartCmd := exec.Command("cmd.exe", "/C", fmt.Sprintf(`ping 127.0.0.1 -n 3 >NUL & start "" "%s"`, exePath))
	restartCmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	_ = restartCmd.Start()

	if triggerShutdown != nil {
		go triggerShutdown()
	}

	return fmt.Sprintf("Aplikasi diperbarui ke v%s dan akan dimulai ulang otomatis.", manifest.Version), nil
}
