package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestMiddlewareDanContext(t *testing.T) {
	t.Run("GET /kesihatan boleh diakses tanpa API key", func(t *testing.T) {
		router := setupRouter(200*time.Millisecond, 20*time.Millisecond)
		req := httptest.NewRequest(http.MethodGet, "/kesihatan", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d; jangkaan 200", rec.Code)
		}
	})

	t.Run("GET /profil tanpa API key ditolak 401", func(t *testing.T) {
		router := setupRouter(200*time.Millisecond, 20*time.Millisecond)
		req := httptest.NewRequest(http.MethodGet, "/profil", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d; jangkaan 401", rec.Code)
		}
	})

	t.Run("GET /profil dengan API key sah membaca pengguna dari context", func(t *testing.T) {
		router := setupRouter(200*time.Millisecond, 20*time.Millisecond)
		req := httptest.NewRequest(http.MethodGet, "/profil", nil)
		req.Header.Set("X-API-Key", "rahsia-123")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d; jangkaan 200", rec.Code)
		}

		var res map[string]string
		if err := json.NewDecoder(rec.Body).Decode(&res); err != nil {
			t.Fatal("gagal decode JSON:", err)
		}
		if res["pengguna"] != "Ali" {
			t.Errorf("pengguna = %q; jangkaan Ali", res["pengguna"])
		}
	})

	t.Run("GET /laporan berjaya apabila selesai sebelum timeout", func(t *testing.T) {
		router := setupRouter(150*time.Millisecond, 20*time.Millisecond)
		req := httptest.NewRequest(http.MethodGet, "/laporan", nil)
		req.Header.Set("X-API-Key", "rahsia-456")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d; jangkaan 200", rec.Code)
		}
	})

	t.Run("GET /laporan memulangkan 504 apabila melebihi timeout context", func(t *testing.T) {
		router := setupRouter(20*time.Millisecond, 150*time.Millisecond)
		req := httptest.NewRequest(http.MethodGet, "/laporan", nil)
		req.Header.Set("X-API-Key", "rahsia-456")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusGatewayTimeout {
			t.Fatalf("status = %d; jangkaan 504", rec.Code)
		}
	})
}
