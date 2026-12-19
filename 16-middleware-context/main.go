package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

// ==================================================
// TOPIK 16: CONTEXT & MIDDLEWARE HTTP
// ==================================================
// 1. context.Context digunakan untuk:
//    - Membawa nilai merentas sempadan API/request (WithValue)
//    - Mengawal pembatalan & had masa / timeout (WithCancel, WithTimeout)
// 2. Middleware ialah fungsi yang membungkus http.Handler:
//    func(http.Handler) http.Handler
//    untuk menambah logging, autentikasi, timeout, dsb. sebelum/selepas handler sebenar.

// Gunakan jenis kunci tersuai (unexported) supaya tidak bertembung dengan pakej lain
type kunciKonteks string

const kunciPengguna kunciKonteks = "pengguna"

// PenggunaDariKonteks membaca nama pengguna yang disimpan dalam context
func PenggunaDariKonteks(ctx context.Context) (string, bool) {
	nama, ok := ctx.Value(kunciPengguna).(string)
	return nama, ok
}

// ==================================================
// 1. MIDDLEWARE LOGGING
// ==================================================

// loggingMiddleware mencatat kaedah, laluan, dan tempoh pemprosesan setiap request
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mula := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s (%v)", r.Method, r.URL.Path, time.Since(mula))
	})
}

// ==================================================
// 2. MIDDLEWARE AUTENTIKASI + context.WithValue
// ==================================================

// authMiddleware menyemak header X-API-Key.
// Jika sah, ia menyimpan nama pengguna ke dalam r.Context().
func authMiddleware(kunciSah map[string]string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			kunci := r.Header.Get("X-API-Key")
			namaPengguna, sah := kunciSah[kunci]
			if !sah {
				tulisJSON(w, http.StatusUnauthorized, map[string]string{
					"ralat": "X-API-Key tiada atau tidak sah",
				})
				return
			}

			// Simpan nama pengguna dalam context baharu dan teruskan ke handler
			ctx := context.WithValue(r.Context(), kunciPengguna, namaPengguna)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// ==================================================
// 3. HANDLER DENGAN context.WithTimeout
// ==================================================

// kerjaPerlahan mensimulasikan operasi pangkalan data / API luar yang mengambil masa
func kerjaPerlahan(ctx context.Context, tempoh time.Duration) (string, error) {
	select {
	case <-time.After(tempoh):
		return "Data berjaya diproses", nil
	case <-ctx.Done():
		// ctx.Err() ialah context.DeadlineExceeded atau context.Canceled
		return "", ctx.Err()
	}
}

func handleProfil(w http.ResponseWriter, r *http.Request) {
	nama, _ := PenggunaDariKonteks(r.Context())
	tulisJSON(w, http.StatusOK, map[string]string{
		"mesej":    fmt.Sprintf("Selamat datang, %s!", nama),
		"pengguna": nama,
	})
}

func handleLaporan(hadMasa time.Duration, tempohKerja time.Duration) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Tetapkan had masa (timeout) berdasarkan r.Context()
		ctx, batal := context.WithTimeout(r.Context(), hadMasa)
		defer batal() // sentiasa panggil cancel/batal untuk elak kebocoran memori

		hasil, err := kerjaPerlahan(ctx, tempohKerja)
		if err != nil {
			tulisJSON(w, http.StatusGatewayTimeout, map[string]string{
				"ralat": "permintaan melebihi had masa: " + err.Error(),
			})
			return
		}

		tulisJSON(w, http.StatusOK, map[string]string{
			"status": hasil,
		})
	}
}

func tulisJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

// rangkaiMiddleware menggabungkan beberapa middleware secara teratur
func rangkaiMiddleware(h http.Handler, senarai ...func(http.Handler) http.Handler) http.Handler {
	for i := len(senarai) - 1; i >= 0; i-- {
		h = senarai[i](h)
	}
	return h
}

func setupRouter(hadMasaLaporan, tempohKerjaLaporan time.Duration) http.Handler {
	mux := http.NewServeMux()

	kunciSah := map[string]string{
		"rahsia-123": "Ali",
		"rahsia-456": "Siti",
	}

	// Laluan awam (tanpa auth)
	mux.HandleFunc("GET /kesihatan", func(w http.ResponseWriter, r *http.Request) {
		tulisJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	// Laluan dilindungi authMiddleware
	auth := authMiddleware(kunciSah)
	mux.Handle("GET /profil", auth(http.HandlerFunc(handleProfil)))
	mux.Handle("GET /laporan", auth(handleLaporan(hadMasaLaporan, tempohKerjaLaporan)))

	// Bungkus keseluruhan mux dengan loggingMiddleware
	return rangkaiMiddleware(mux, loggingMiddleware)
}

func main() {
	router := setupRouter(200*time.Millisecond, 50*time.Millisecond)

	fmt.Println("Server berjalan di http://localhost:8080")
	fmt.Println("Cuba:")
	fmt.Println("  GET  /kesihatan")
	fmt.Println("  GET  /profil   (Header: X-API-Key: rahsia-123)")
	fmt.Println("  GET  /laporan  (Header: X-API-Key: rahsia-123)")

	log.Fatal(http.ListenAndServe(":8080", router))
}
