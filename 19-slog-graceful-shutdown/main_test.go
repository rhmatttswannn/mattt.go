package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestSlogDanGracefulShutdown(t *testing.T) {
	t.Run("Logger JSON menulis atribut berstruktur dengan betul", func(t *testing.T) {
		var buf bytes.Buffer
		logger := buatLogger(&buf, slog.LevelInfo)

		logger.Debug("mesej debug ini patut ditapis")
		logger.Info("pengguna log masuk", slog.String("nama", "Ali"), slog.Int("cubaan", 1))

		baris := strings.TrimSpace(buf.String())
		if strings.Contains(baris, "debug") {
			t.Fatalf("tahap Debug tidak sepatutnya dicatat: %s", baris)
		}

		var rekod map[string]any
		if err := json.Unmarshal([]byte(baris), &rekod); err != nil {
			t.Fatalf("output log bukan JSON sah: %v (%s)", err, baris)
		}

		if rekod["perkhidmatan"] != "api-demo" {
			t.Errorf("perkhidmatan = %v; jangkaan api-demo", rekod["perkhidmatan"])
		}
		if rekod["nama"] != "Ali" {
			t.Errorf("nama = %v; jangkaan Ali", rekod["nama"])
		}
	})

	t.Run("Graceful shutdown menunggu permintaan yang sedang berjalan", func(t *testing.T) {
		var buf bytes.Buffer
		logger := buatLogger(&buf, slog.LevelInfo)
		router := binaRouter(logger)

		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}

		ctx, batal := context.WithCancel(context.Background())
		defer batal()

		selesaiServer := make(chan error, 1)
		go func() {
			selesaiServer <- jalankanServer(ctx, ln, router, logger, 2*time.Second)
		}()

		// Mulakan permintaan yang mengambil masa 120ms
		keputusanHTTP := make(chan string, 1)
		ralatHTTP := make(chan error, 1)
		go func() {
			resp, err := http.Get("http://" + ln.Addr().String() + "/kerja?ms=120")
			if err != nil {
				ralatHTTP <- err
				return
			}
			defer resp.Body.Close()
			body, _ := io.ReadAll(resp.Body)
			keputusanHTTP <- string(body)
		}()

		// Beri masa sekejap supaya permintaan masuk ke handler, kemudian batalkan ctx
		time.Sleep(30 * time.Millisecond)
		batal()

		select {
		case err := <-ralatHTTP:
			t.Fatalf("permintaan gagal semasa shutdown: %v", err)
		case badan := <-keputusanHTTP:
			if badan != "kerja selesai" {
				t.Errorf("badan respons = %q; jangkaan 'kerja selesai'", badan)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("permintaan HTTP tamat masa")
		}

		if err := <-selesaiServer; err != nil {
			t.Fatalf("jalankanServer memulangkan ralat: %v", err)
		}
	})
}
