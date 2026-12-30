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

func isExistingInstance(url string) bool {
	client := &http.Client{Timeout: 400 * time.Millisecond}
	resp, err := client.Get(url + "/api/health")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false
	}
	var payload struct {
		App string `json:"app"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return false
	}
	return payload.App == "pkp-generator"
}

func main() {
	updater.CleanupOldBinary()
	noBrowser := flag.Bool("no-browser", false, "Jalankan server tanpa membuka jendela browser/app")
	dataDirFlag := flag.String("data-dir", "", "Direktori penyimpanan pkp_data.json dan Output_Laporan")
	flag.Parse()

	if os.Getenv("PKP_NO_BROWSER") == "1" {
		*noBrowser = true
	}

	// Single-instance check pada port standar
	preferredURL := "http://" + preferredAddr
	if isExistingInstance(preferredURL) {
		if !*noBrowser {
			openAppWindow(preferredURL)
		}
		return
	}

	baseDir := *dataDirFlag
	if baseDir == "" {
		baseDir = store.ResolveBaseDir()
	}
	st, err := store.Open(baseDir)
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
