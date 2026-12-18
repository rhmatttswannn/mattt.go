package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Menguji semua endpoint REST API tanpa perlu jalankan server sebenar
func TestRESTAPIBuku(t *testing.T) {
	kedai := BuatKedaiBuku()
	router := setupRouter(kedai)

	t.Run("GET /buku memulangkan senarai awal", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/buku", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d; jangkaan 200", rec.Code)
		}

		var senarai []Buku
		if err := json.NewDecoder(rec.Body).Decode(&senarai); err != nil {
			t.Fatal("gagal decode JSON:", err)
		}
		if len(senarai) != 2 {
			t.Errorf("jumlah buku = %d; jangkaan 2", len(senarai))
		}
	})

	t.Run("POST /buku menambah buku baharu", func(t *testing.T) {
		body := bytes.NewBufferString(`{"tajuk":"Go Testing","penulis":"Kumar","tahun":2026}`)
		req := httptest.NewRequest(http.MethodPost, "/buku", body)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusCreated {
			t.Fatalf("status = %d; jangkaan 201", rec.Code)
		}

		var dicipta Buku
		if err := json.NewDecoder(rec.Body).Decode(&dicipta); err != nil {
			t.Fatal("gagal decode JSON:", err)
		}
		if dicipta.ID != 3 || dicipta.Tajuk != "Go Testing" {
			t.Errorf("buku tidak sepadan: %+v", dicipta)
		}
	})

	t.Run("GET /buku/3 mendapatkan buku baharu", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/buku/3", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d; jangkaan 200", rec.Code)
		}
	})

	t.Run("PUT /buku/3 mengemaskini buku", func(t *testing.T) {
		body := bytes.NewBufferString(`{"tajuk":"Go Testing Edisi 2","penulis":"Kumar","tahun":2027}`)
		req := httptest.NewRequest(http.MethodPut, "/buku/3", body)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d; jangkaan 200", rec.Code)
		}

		var dikemaskini Buku
		if err := json.NewDecoder(rec.Body).Decode(&dikemaskini); err != nil {
			t.Fatal("gagal decode JSON:", err)
		}
		if dikemaskini.Tajuk != "Go Testing Edisi 2" {
			t.Errorf("tajuk = %q; jangkaan Go Testing Edisi 2", dikemaskini.Tajuk)
		}
	})

	t.Run("DELETE /buku/3 memadam buku", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/buku/3", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusNoContent {
			t.Fatalf("status = %d; jangkaan 204", rec.Code)
		}

		// Semak semula sudah tiada
		reqGet := httptest.NewRequest(http.MethodGet, "/buku/3", nil)
		recGet := httptest.NewRecorder()
		router.ServeHTTP(recGet, reqGet)
		if recGet.Code != http.StatusNotFound {
			t.Errorf("status selepas padam = %d; jangkaan 404", recGet.Code)
		}
	})
}
