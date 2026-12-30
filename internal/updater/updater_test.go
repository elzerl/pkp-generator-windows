package updater

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"pkp-generator/internal/model"
)

func TestCompareSemVer(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"1.1.0", "1.0.0", 1},
		{"v1.2.0", "1.1.9", 1},
		{"1.1.0", "v1.1.0", 0},
		{"1.0.9", "1.1.0", -1},
		{"2.0", "1.9.9", 1},
	}
	for _, tc := range cases {
		if got := CompareSemVer(tc.a, tc.b); got != tc.want {
			t.Errorf("CompareSemVer(%q, %q) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestCheckUpdateFromURL(t *testing.T) {
	var manifest model.UpdateManifest
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(manifest)
	}))
	defer ts.Close()

	manifest = model.UpdateManifest{
		Version:     "1.2.0",
		ReleasedAt:  "2027-01-10",
		DownloadURL: ts.URL + "/PKP-Generator.exe",
		Changelog:   []string{"Peningkatan kecepatan"},
	}
	res, err := CheckUpdateFromURL(context.Background(), ts.URL+"/version.json")
	if err != nil {
		t.Fatalf("CheckUpdateFromURL failed: %v", err)
	}
	if !res.UpdateAvailable || res.LatestVersion != "1.2.0" {
		t.Fatalf("expected update available to 1.2.0, got %+v", res)
	}

	manifest.Version = CurrentVersion
	res2, err := CheckUpdateFromURL(context.Background(), ts.URL+"/version.json")
	if err != nil {
		t.Fatalf("CheckUpdateFromURL failed: %v", err)
	}
	if res2.UpdateAvailable {
		t.Fatalf("did not expect update available when same version (%s)", CurrentVersion)
	}
}

func TestDownloadAndVerify(t *testing.T) {
	fakePE := []byte("MZ\x90\x00fake-windows-executable-payload")
	sum := sha256.Sum256(fakePE)
	goodHash := hex.EncodeToString(sum[:])

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/bad.exe" {
			_, _ = w.Write([]byte("<html>Not Found</html>"))
			return
		}
		_, _ = w.Write(fakePE)
	}))
	defer ts.Close()

	tmp := t.TempDir()

	// Valid PE + matching hash
	gotHash, err := DownloadAndVerify(context.Background(), ts.URL+"/ok.exe", goodHash, filepath.Join(tmp, "ok.exe"), true)
	if err != nil || gotHash != goodHash {
		t.Fatalf("expected valid download, got hash=%q err=%v", gotHash, err)
	}

	// Bad SHA-256 rejected
	if _, err := DownloadAndVerify(context.Background(), ts.URL+"/ok.exe", strings.Repeat("0", 64), filepath.Join(tmp, "badhash.exe"), true); err == nil {
		t.Fatalf("expected SHA-256 mismatch error")
	}

	// Non-PE HTML body rejected
	if _, err := DownloadAndVerify(context.Background(), ts.URL+"/bad.exe", "", filepath.Join(tmp, "badpe.exe"), true); err == nil {
		t.Fatalf("expected PE header validation error")
	}
}
