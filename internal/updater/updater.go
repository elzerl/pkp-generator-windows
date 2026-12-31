package updater

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"pkp-generator/internal/model"
)

// CurrentVersion adalah versi build aplikasi saat ini.
const CurrentVersion = "1.5.0"

func normalizeRepoCfg(cfg model.UpdateConfig) (owner, repo, branch string) {
	owner = strings.TrimSpace(cfg.RepoOwner)
	if owner == "" {
		owner = "elzerl"
	}
	repo = strings.TrimSpace(cfg.RepoName)
	if repo == "" {
		repo = "pkp-generator-windows"
	}
	branch = strings.TrimSpace(cfg.Branch)
	if branch == "" {
		branch = "main"
	}
	return owner, repo, branch
}

// ManifestURL membentuk URL raw version.json utama pada repository GitHub.
func ManifestURL(cfg model.UpdateConfig) string {
	owner, repo, branch := normalizeRepoCfg(cfg)
	return fmt.Sprintf("https://raw.githubusercontent.com/%s/%s/%s/version.json", owner, repo, branch)
}

// FallbackManifestURLs mengembalikan daftar URL manifest berurutan (raw GitHub -> GitHub API tanpa cache -> jsDelivr).
func FallbackManifestURLs(cfg model.UpdateConfig) []string {
	owner, repo, branch := normalizeRepoCfg(cfg)
	return []string{
		fmt.Sprintf("https://raw.githubusercontent.com/%s/%s/%s/version.json", owner, repo, branch),
		fmt.Sprintf("https://api.github.com/repos/%s/%s/contents/version.json?ref=%s", owner, repo, branch),
		fmt.Sprintf("https://cdn.jsdelivr.net/gh/%s/%s@%s/version.json", owner, repo, branch),
	}
}

// CompareSemVer membandingkan dua versi semver (mengembalikan 1 jika a > b, -1 jika a < b, 0 jika sama).
func CompareSemVer(a, b string) int {
	pa := parseSemVer(a)
	pb := parseSemVer(b)
	for i := 0; i < 3; i++ {
		if pa[i] > pb[i] {
			return 1
		}
		if pa[i] < pb[i] {
			return -1
		}
	}
	return 0
}

func parseSemVer(v string) [3]int {
	v = strings.TrimSpace(v)
	v = strings.TrimPrefix(strings.TrimPrefix(v, "v"), "V")
	if idx := strings.IndexAny(v, "-+"); idx >= 0 {
		v = v[:idx]
	}
	parts := strings.Split(v, ".")
	var out [3]int
	for i := 0; i < 3 && i < len(parts); i++ {
		n, err := strconv.Atoi(strings.TrimSpace(parts[i]))
		if err == nil && n >= 0 {
			out[i] = n
		}
	}
	return out
}

// CheckUpdate mengecek pembaruan ke GitHub dengan mencoba daftar URL fallback secara berurutan.
func CheckUpdate(ctx context.Context, cfg model.UpdateConfig) (model.UpdateCheckResult, error) {
	urls := FallbackManifestURLs(cfg)
	var lastErr error
	for _, u := range urls {
		res, err := CheckUpdateFromURL(ctx, u)
		if err == nil {
			return res, nil
		}
		lastErr = err
	}
	return model.UpdateCheckResult{}, fmt.Errorf("semua sumber pembaruan GitHub gagal dihubungi: %w", lastErr)
}

// CheckUpdateFromURL membaca manifest version.json dari URL tertentu dan membandingkan dengan CurrentVersion.
func CheckUpdateFromURL(ctx context.Context, manifestURL string) (model.UpdateCheckResult, error) {
	sep := "?"
	if strings.Contains(manifestURL, "?") {
		sep = "&"
	}
	fetchURL := fmt.Sprintf("%s%st=%d", manifestURL, sep, time.Now().Unix())

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fetchURL, nil)
	if err != nil {
		return model.UpdateCheckResult{}, err
	}
	req.Header.Set("Cache-Control", "no-cache")
	req.Header.Set("Pragma", "no-cache")
	req.Header.Set("User-Agent", "PKP-Generator/"+CurrentVersion)
	if strings.Contains(manifestURL, "api.github.com/repos/") {
		req.Header.Set("Accept", "application/vnd.github.raw+json")
	}

	client := &http.Client{Timeout: 12 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return model.UpdateCheckResult{}, fmt.Errorf("gagal terhubung ke server update GitHub: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return model.UpdateCheckResult{}, fmt.Errorf("gagal memeriksa versi terbaru (HTTP %d)", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return model.UpdateCheckResult{}, err
	}

	var manifest model.UpdateManifest
	if err := json.Unmarshal(body, &manifest); err != nil {
		return model.UpdateCheckResult{}, fmt.Errorf("format version.json tidak valid: %w", err)
	}
	if strings.TrimSpace(manifest.Version) == "" {
		return model.UpdateCheckResult{}, errors.New("version.json tidak mencantumkan nomor versi")
	}

	return model.UpdateCheckResult{
		CurrentVersion:  CurrentVersion,
		LatestVersion:   strings.TrimSpace(manifest.Version),
		UpdateAvailable: CompareSemVer(manifest.Version, CurrentVersion) > 0,
		DownloadURL:     strings.TrimSpace(manifest.DownloadURL),
		SetupURL:        strings.TrimSpace(manifest.SetupURL),
		SetupSHA256:     strings.ToLower(strings.TrimSpace(manifest.SetupSHA256)),
		ReleasedAt:      strings.TrimSpace(manifest.ReleasedAt),
		SHA256:          strings.ToLower(strings.TrimSpace(manifest.SHA256)),
		Changelog:       manifest.Changelog,
		CheckedAt:       time.Now().Format(time.RFC3339),
		Source:          manifestURL,
	}, nil
}

// DownloadAndVerify mengunduh binary pembaruan, memvalidasi header PE ("MZ") jika diminta, dan memeriksa SHA-256.
func DownloadAndVerify(ctx context.Context, downloadURL, expectedSHA256, destPath string, requirePE bool) (string, error) {
	if strings.TrimSpace(downloadURL) == "" {
		return "", errors.New("URL unduhan pembaruan kosong")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, downloadURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "PKP-Generator/"+CurrentVersion)

	client := &http.Client{Timeout: 120 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("gagal mengunduh pembaruan: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unduhan gagal (HTTP %d)", resp.StatusCode)
	}

	out, err := os.OpenFile(destPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return "", err
	}

	cleanup := func() {
		_ = out.Close()
		_ = os.Remove(destPath)
	}

	hasher := sha256.New()
	reader := io.LimitReader(resp.Body, 100<<20) // maks 100 MB

	buf := make([]byte, 32*1024)
	var firstBytes []byte
	for {
		n, rerr := reader.Read(buf)
		if n > 0 {
			if len(firstBytes) < 2 {
				need := 2 - len(firstBytes)
				if need > n {
					need = n
				}
				firstBytes = append(firstBytes, buf[:need]...)
			}
			if _, werr := out.Write(buf[:n]); werr != nil {
				cleanup()
				return "", werr
			}
			_, _ = hasher.Write(buf[:n])
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			cleanup()
			return "", rerr
		}
	}

	if err := out.Close(); err != nil {
		_ = os.Remove(destPath)
		return "", err
	}

	if requirePE {
		if len(firstBytes) < 2 || firstBytes[0] != 'M' || firstBytes[1] != 'Z' {
			_ = os.Remove(destPath)
			return "", errors.New("file yang diunduh bukan executable Windows (.exe) yang valid")
		}
	}

	gotHash := strings.ToLower(hex.EncodeToString(hasher.Sum(nil)))
	wantHash := strings.ToLower(strings.TrimSpace(expectedSHA256))
	if wantHash != "" && gotHash != wantHash {
		_ = os.Remove(destPath)
		return "", fmt.Errorf("verifikasi SHA-256 gagal (diharapkan %s, diterima %s)", wantHash, gotHash)
	}

	return gotHash, nil
}
