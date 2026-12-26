package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestEmbedDanTemplate(t *testing.T) {
	router, err := binaRouter()
	if err != nil {
		t.Fatalf("binaRouter gagal: %v", err)
	}

	t.Run("GET / merender templat HTML terbenam", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/?nama=Siti", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d; jangkaan 200", rec.Code)
		}

		badan := rec.Body.String()
		if !strings.Contains(badan, "<h1>Nota Belajar Go</h1>") {
			t.Errorf("tajuk tidak dijumpai dalam HTML")
		}
		if !strings.Contains(badan, "<strong>Siti</strong>") {
			t.Errorf("nama pengguna tidak dirender dalam HTML")
		}
	})

	t.Run("html/template melarikan aksara berbahaya (anti-XSS)", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/?nama=%3Cscript%3Ealert(1)%3C/script%3E", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		badan := rec.Body.String()
		if strings.Contains(badan, "<script>alert(1)</script>") {
			t.Fatal("skrip mentah tidak sepatutnya wujud dalam HTML")
		}
		if !strings.Contains(badan, "&lt;script&gt;alert(1)&lt;/script&gt;") {
			t.Errorf("jangkaan skrip dilarikan dengan entiti HTML")
		}
	})

	t.Run("GET /aset/gaya.css menyajikan fail statik terbenam", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/aset/gaya.css", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d; jangkaan 200", rec.Code)
		}
		if !strings.Contains(rec.Body.String(), ".kad") {
			t.Errorf("kandungan CSS tidak dijumpai")
		}
	})
}
