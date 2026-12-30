//go:build !windows

package updater

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"pkp-generator/internal/model"
)

// CleanupOldBinary tidak melakukan apa pun pada sistem non-Windows.
func CleanupOldBinary() {}

// ApplyUpdate pada non-Windows mengunduh dan memverifikasi file .exe ke folder Output_Laporan tanpa menimpa binary Linux.
func ApplyUpdate(ctx context.Context, manifest model.UpdateManifest, outputDir string, triggerShutdown func()) (string, error) {
	_ = triggerShutdown
	if outputDir == "" {
		outputDir = "Output_Laporan"
	}
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return "", err
	}
	ver := strings.TrimPrefix(strings.TrimSpace(manifest.Version), "v")
	if ver == "" {
		ver = "latest"
	}
	dest := filepath.Join(outputDir, fmt.Sprintf("PKP-Generator-v%s.exe", ver))
	if _, err := DownloadAndVerify(ctx, manifest.DownloadURL, manifest.SHA256, dest, true); err != nil {
		return "", err
	}
	return fmt.Sprintf("File pembaruan v%s berhasil diunduh & diverifikasi ke %s", ver, dest), nil
}
