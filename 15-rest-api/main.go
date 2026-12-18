package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

// ============================================
// TOPIK 15: REST API ASAS DENGAN net/http
// ============================================
// Go boleh membina web server & REST API menggunakan
// standard library sahaja (net/http + encoding/json)
// tanpa perlu framework luar!

// Buku — model data yang akan dihantar/diterima sebagai JSON
type Buku struct {
	ID      int    `json:"id"`
	Tajuk   string `json:"tajuk"`
	Penulis string `json:"penulis"`
	Tahun   int    `json:"tahun"`
}

// ResponsRalat — format JSON seragam apabila berlaku ralat
type ResponsRalat struct {
	Ralat string `json:"ralat"`
}

// KedaiBuku — simpan data dalam memori dengan selamat (thread-safe)
type KedaiBuku struct {
	mu     sync.RWMutex
	senarai map[int]Buku
	nextID int
}

func BuatKedaiBuku() *KedaiBuku {
	return &KedaiBuku{
		senarai: map[int]Buku{
			1: {ID: 1, Tajuk: "Belajar Go dari Sifar", Penulis: "Ali", Tahun: 2025},
			2: {ID: 2, Tajuk: "Asas Goroutine", Penulis: "Siti", Tahun: 2026},
		},
		nextID: 3,
	}
}

// Helper untuk hantar respons JSON
func tulisJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

// Handler untuk /buku (GET semua, POST tambah baharu)
func (k *KedaiBuku) handleBuku(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		k.mu.RLock()
		hasil := make([]Buku, 0, len(k.senarai))
		for _, b := range k.senarai {
			hasil = append(hasil, b)
		}
		k.mu.RUnlock()
		tulisJSON(w, http.StatusOK, hasil)

	case http.MethodPost:
		var baru Buku
		if err := json.NewDecoder(r.Body).Decode(&baru); err != nil {
			tulisJSON(w, http.StatusBadRequest, ResponsRalat{Ralat: "JSON tidak sah"})
			return
		}
		if strings.TrimSpace(baru.Tajuk) == "" || strings.TrimSpace(baru.Penulis) == "" {
			tulisJSON(w, http.StatusBadRequest, ResponsRalat{Ralat: "tajuk dan penulis wajib diisi"})
			return
		}

		k.mu.Lock()
		baru.ID = k.nextID
		k.nextID++
		k.senarai[baru.ID] = baru
		k.mu.Unlock()

		tulisJSON(w, http.StatusCreated, baru)

	default:
		tulisJSON(w, http.StatusMethodNotAllowed, ResponsRalat{Ralat: "kaedah HTTP tidak dibenarkan"})
	}
}

// Handler untuk /buku/{id} (GET satu, PUT kemaskini, DELETE padam)
func (k *KedaiBuku) handleBukuByID(w http.ResponseWriter, r *http.Request) {
	// Ambil ID dari URL: /buku/1 → "1"
	idStr := strings.TrimPrefix(r.URL.Path, "/buku/")
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		tulisJSON(w, http.StatusBadRequest, ResponsRalat{Ralat: "ID tidak sah"})
		return
	}

	switch r.Method {
	case http.MethodGet:
		k.mu.RLock()
		buku, ada := k.senarai[id]
		k.mu.RUnlock()
		if !ada {
			tulisJSON(w, http.StatusNotFound, ResponsRalat{Ralat: "buku tidak dijumpai"})
			return
		}
		tulisJSON(w, http.StatusOK, buku)

	case http.MethodPut:
		var kemaskini Buku
		if err := json.NewDecoder(r.Body).Decode(&kemaskini); err != nil {
			tulisJSON(w, http.StatusBadRequest, ResponsRalat{Ralat: "JSON tidak sah"})
			return
		}

		k.mu.Lock()
		_, ada := k.senarai[id]
		if !ada {
			k.mu.Unlock()
			tulisJSON(w, http.StatusNotFound, ResponsRalat{Ralat: "buku tidak dijumpai"})
			return
		}
		kemaskini.ID = id
		k.senarai[id] = kemaskini
		k.mu.Unlock()

		tulisJSON(w, http.StatusOK, kemaskini)

	case http.MethodDelete:
		k.mu.Lock()
		_, ada := k.senarai[id]
		if !ada {
			k.mu.Unlock()
			tulisJSON(w, http.StatusNotFound, ResponsRalat{Ralat: "buku tidak dijumpai"})
			return
		}
		delete(k.senarai, id)
		k.mu.Unlock()

		w.WriteHeader(http.StatusNoContent)

	default:
		tulisJSON(w, http.StatusMethodNotAllowed, ResponsRalat{Ralat: "kaedah HTTP tidak dibenarkan"})
	}
}

// setupRouter mendaftarkan semua laluan (routes)
func setupRouter(k *KedaiBuku) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			tulisJSON(w, http.StatusNotFound, ResponsRalat{Ralat: "laluan tidak wujud"})
			return
		}
		tulisJSON(w, http.StatusOK, map[string]string{
			"mesej": "Selamat datang ke API Kedai Buku Go!",
		})
	})
	mux.HandleFunc("/buku", k.handleBuku)
	mux.HandleFunc("/buku/", k.handleBukuByID)
	return mux
}

func main() {
	kedai := BuatKedaiBuku()
	router := setupRouter(kedai)

	alamat := ":8080"
	fmt.Println("🚀 Server REST API berjalan di http://localhost" + alamat)
	fmt.Println("   GET    /buku      - senarai semua buku")
	fmt.Println("   POST   /buku      - tambah buku baharu")
	fmt.Println("   GET    /buku/{id} - dapatkan satu buku")
	fmt.Println("   PUT    /buku/{id} - kemaskini buku")
	fmt.Println("   DELETE /buku/{id} - padam buku")

	log.Fatal(http.ListenAndServe(alamat, router))
}
