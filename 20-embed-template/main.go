package main

import (
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
)

// ==================================================
// TOPIK 20: EMBEDDED FILES (embed) & HTML TEMPLATE
// ==================================================
// 1. Direktif `//go:embed` memasukkan fail statik (HTML, CSS, JSON, SQL)
//    terus ke dalam binari Go semasa kompilasi.
// 2. `html/template` menjana HTML secara selamat dan secara automatik
//    menghindari serangan XSS (auto-escaping).

//go:embed aset/*
var sistemFailAset embed.FS

// DataHalaman ialah model data yang dihantar ke templat HTML
type DataHalaman struct {
	Tajuk    string
	Pengguna string
	Topik    []string
}

// binaRouter menyediakan laluan templat HTML dan fail statik terbenam
func binaRouter() (http.Handler, error) {
	// Parse templat terus daripada embed.FS
	tmpl, err := template.ParseFS(sistemFailAset, "aset/index.html")
	if err != nil {
		return nil, fmt.Errorf("gagal parse templat: %w", err)
	}

	// Sub-sistem fail untuk menyajikan /aset/* tanpa awalan berganda
	subAset, err := fs.Sub(sistemFailAset, "aset")
	if err != nil {
		return nil, fmt.Errorf("gagal buka sub-direktori aset: %w", err)
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		pengguna := r.URL.Query().Get("nama")
		if pengguna == "" {
			pengguna = "Pelajar Go"
		}

		data := DataHalaman{
			Tajuk:    "Nota Belajar Go",
			Pengguna: pengguna,
			Topik: []string{
				"REST API dengan net/http",
				"Context & Middleware",
				"Generics & Worker Pool",
				"Embedded Files & HTML Template",
			},
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := tmpl.Execute(w, data); err != nil {
			http.Error(w, "ralat merender templat", http.StatusInternalServerError)
		}
	})

	// Sajikan fail statik terbenam (contoh: /aset/gaya.css)
	mux.Handle("GET /aset/", http.StripPrefix("/aset/", http.FileServerFS(subAset)))

	return mux, nil
}

func main() {
	router, err := binaRouter()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Server berjalan di http://localhost:8080")
	fmt.Println("Cuba:")
	fmt.Println("  http://localhost:8080/")
	fmt.Println("  http://localhost:8080/?nama=Ali")
	fmt.Println("  http://localhost:8080/aset/gaya.css")

	log.Fatal(http.ListenAndServe(":8080", router))
}
