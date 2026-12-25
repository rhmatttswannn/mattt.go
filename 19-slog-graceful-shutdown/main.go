package main

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// ==================================================
// TOPIK 19: STRUCTURED LOGGING (log/slog) & GRACEFUL SHUTDOWN
// ==================================================
// 1. `log/slog` (Go 1.21+) menyediakan log berstruktur (JSON / Text)
//    dengan pasangan kunci-nilai yang mudah diindeks oleh sistem pemantauan.
// 2. Graceful Shutdown (`srv.Shutdown(ctx)`) memastikan permintaan HTTP yang sedang
//    diproses sempat diselesaikan sebelum server berhenti apabila menerima isyarat
//    SIGINT (Ctrl+C) atau SIGTERM.

// buatLogger menghasilkan logger JSON berstruktur dengan tahap log tertentu
func buatLogger(output io.Writer, tahap slog.Level) *slog.Logger {
	pilihan := &slog.HandlerOptions{
		Level: tahap,
	}
	handler := slog.NewJSONHandler(output, pilihan)
	return slog.New(handler).With(
		slog.String("perkhidmatan", "api-demo"),
	)
}

// binaRouter membina laluan HTTP dengan middleware log berstruktur
func binaRouter(logger *slog.Logger) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /kesihatan", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	// Laluan lambat untuk menguji graceful shutdown
	mux.HandleFunc("GET /kerja", func(w http.ResponseWriter, r *http.Request) {
		tempoh := 50 * time.Millisecond
		if q := r.URL.Query().Get("ms"); q != "" {
			if d, err := time.ParseDuration(q + "ms"); err == nil {
				tempoh = d
			}
		}

		select {
		case <-time.After(tempoh):
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("kerja selesai"))
		case <-r.Context().Done():
			http.Error(w, "dibatalkan", http.StatusRequestTimeout)
		}
	})

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mula := time.Now()
		mux.ServeHTTP(w, r)
		logger.Info("permintaan HTTP",
			slog.String("kaedah", r.Method),
			slog.String("laluan", r.URL.Path),
			slog.Duration("tempoh", time.Since(mula)),
		)
	})
}

// jalankanServer memulakan server HTTP pada listener yang diberi dan menutupnya
// secara tertib (graceful shutdown) apabila `ctx` dibatalkan.
func jalankanServer(
	ctx context.Context,
	ln net.Listener,
	handler http.Handler,
	logger *slog.Logger,
	hadTutup time.Duration,
) error {
	srv := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	ralatServer := make(chan error, 1)
	go func() {
		logger.Info("server bermula", slog.String("alamat", ln.Addr().String()))
		if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			ralatServer <- err
		}
		close(ralatServer)
	}()

	select {
	case err := <-ralatServer:
		return err
	case <-ctx.Done():
		logger.Info("isyarat berhenti diterima, memulakan graceful shutdown...")
		ctxTutup, batal := context.WithTimeout(context.Background(), hadTutup)
		defer batal()

		if err := srv.Shutdown(ctxTutup); err != nil {
			logger.Error("graceful shutdown gagal", slog.Any("ralat", err))
			return err
		}
		logger.Info("server berhenti dengan selamat")
		return nil
	}
}

func main() {
	logger := buatLogger(os.Stdout, slog.LevelInfo)

	// Tangkap SIGINT (Ctrl+C) dan SIGTERM secara automatik ke dalam context
	ctx, henti := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer henti()

	ln, err := net.Listen("tcp", ":8080")
	if err != nil {
		logger.Error("gagal membuka port", slog.Any("ralat", err))
		os.Exit(1)
	}

	router := binaRouter(logger)
	if err := jalankanServer(ctx, ln, router, logger, 5*time.Second); err != nil {
		logger.Error("server tamat dengan ralat", slog.Any("ralat", err))
		os.Exit(1)
	}
}
