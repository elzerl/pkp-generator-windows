package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"pkp-generator/internal/server"
	"pkp-generator/internal/store"
	"pkp-generator/internal/updater"
)

const preferredAddr = "127.0.0.1:18420"

func checkExistingInstance(url string) (bool, string) {
	client := &http.Client{Timeout: 400 * time.Millisecond}
	resp, err := client.Get(url + "/api/health")
	if err != nil {
		return false, ""
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false, ""
	}
	var payload struct {
		App     string `json:"app"`
		Version string `json:"version"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return false, ""
	}
	return payload.App == "pkp-generator", payload.Version
}

func waitForOldInstanceShutdown(url string) {
	client := &http.Client{Timeout: 600 * time.Millisecond}
	req, err := http.NewRequest(http.MethodPost, url+"/api/shutdown", nil)
	if err == nil {
		if resp, err := client.Do(req); err == nil {
			_ = resp.Body.Close()
		}
	}
	deadline := time.Now().Add(2500 * time.Millisecond)
	for time.Now().Before(deadline) {
		time.Sleep(100 * time.Millisecond)
		running, _ := checkExistingInstance(url)
		if !running {
			return
		}
	}
}

func main() {
	updater.CleanupOldBinary()
	noBrowser := flag.Bool("no-browser", false, "Jalankan server tanpa membuka jendela browser/app")
	dataDirFlag := flag.String("data-dir", "", "Direktori penyimpanan pkp_data.json dan Output_Laporan")
	flag.Parse()

	if os.Getenv("PKP_NO_BROWSER") == "1" {
		*noBrowser = true
	}

	// Single-instance check pada port standar: ambil alih bila instance lama berbeda versi
	preferredURL := "http://" + preferredAddr
	if running, ver := checkExistingInstance(preferredURL); running {
		if ver == updater.CurrentVersion {
			if !*noBrowser {
				openAppWindow(preferredURL)
			}
			return
		}
		fmt.Printf("Menggantikan instance lama v%s dengan v%s...\n", ver, updater.CurrentVersion)
		waitForOldInstanceShutdown(preferredURL)
	}

	baseDir := *dataDirFlag
	vaultDir := store.ResolvePersistentVaultDir()
	if baseDir == "" {
		baseDir = store.ResolveBaseDir()
	} else {
		// Isolasi eksplisit bila user/test memberikan flag --data-dir
		vaultDir = ""
	}
	st, err := store.OpenWithVault(baseDir, vaultDir, updater.CurrentVersion)
	if err != nil {
		log.Fatalf("Gagal membuka penyimpanan lokal: %v", err)
	}

	ln, err := net.Listen("tcp", preferredAddr)
	if err != nil {
		ln, err = net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			log.Fatalf("Gagal membuka port lokal: %v", err)
		}
	}
	appURL := "http://" + ln.Addr().String()

	shutdownCh := make(chan struct{}, 1)
	srv := server.New(st, func() {
		select {
		case shutdownCh <- struct{}{}:
		default:
		}
	})

	httpServer := &http.Server{
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		if err := httpServer.Serve(ln); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server HTTP berhenti: %v", err)
		}
	}()

	fmt.Printf("PKP Generator berjalan di %s\n", appURL)
	fmt.Printf("Database lokal: %s\n", st.DataPath())

	if !*noBrowser {
		go func() {
			time.Sleep(250 * time.Millisecond)
			openAppWindow(appURL)
		}()
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	select {
	case <-shutdownCh:
		time.Sleep(200 * time.Millisecond)
	case <-sigCh:
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_ = httpServer.Shutdown(ctx)
}
