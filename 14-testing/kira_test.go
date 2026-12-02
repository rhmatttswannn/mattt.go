package kira

import (
	"math"
	"testing"
)

// ============================================
// FAIL: kira_test.go
// ============================================
// Peraturan naming test dalam Go:
// 1. Nama fail MESTI berakhir dengan _test.go
// 2. Nama fungsi test MESTI bermula dengan Test
// 3. Parameter MESTI (t *testing.T)
// Jalankan dengan: go test ./...
// ============================================

// ==========================================
// A: TEST ASAS
// ==========================================

func TestTambah(t *testing.T) {
	hasil := Tambah(3, 4)
	jangkaan := 7
	if hasil != jangkaan {
		t.Errorf("Tambah(3, 4) = %d; jangkaan %d", hasil, jangkaan)
	}
}

func TestTolak(t *testing.T) {
	hasil := Tolak(10, 3)
	if hasil != 7 {
		t.Errorf("Tolak(10, 3) = %d; jangkaan 7", hasil)
	}
}

func TestKali(t *testing.T) {
	hasil := Kali(5, 6)
	if hasil != 30 {
		t.Errorf("Kali(5, 6) = %d; jangkaan 30", hasil)
	}
}

// ==========================================
// B: TEST DENGAN TABLE-DRIVEN TEST
// (cara paling popular dalam Go!)
// ==========================================

func TestBahagi(t *testing.T) {
	// Senarai kes ujian dalam bentuk jadual
	kes := []struct {
		nama     string
		a, b     float64
		jangkaan float64
		adaError bool
	}{
		{"bahagi biasa", 10, 2, 5.0, false},
		{"bahagi pecahan", 7, 2, 3.5, false},
		{"bahagi dengan sifar", 5, 0, 0, true},
		{"nombor negatif", -9, 3, -3.0, false},
		{"dua negatif", -8, -2, 4.0, false},
	}

	for _, k := range kes {
		t.Run(k.nama, func(t *testing.T) {
			hasil, err := Bahagi(k.a, k.b)

			if k.adaError {
				if err == nil {
					t.Errorf("Jangkaan error, tapi tiada error")
				}
			} else {
				if err != nil {
					t.Errorf("Tidak jangkakan error: %v", err)
				}
				if hasil != k.jangkaan {
					t.Errorf("Bahagi(%.1f, %.1f) = %.1f; jangkaan %.1f",
						k.a, k.b, hasil, k.jangkaan)
				}
			}
		})
	}
}

func TestFaktorial(t *testing.T) {
	kes := []struct {
		input    int
		jangkaan int
		adaError bool
	}{
		{0, 1, false},
		{1, 1, false},
		{5, 120, false},
		{7, 5040, false},
		{10, 3628800, false},
		{-1, 0, true}, // kes error
	}

	for _, k := range kes {
		hasil, err := Faktorial(k.input)

		if k.adaError {
			if err == nil {
				t.Errorf("Faktorial(%d): jangkaan error, tapi tiada", k.input)
			}
		} else {
			if err != nil {
				t.Errorf("Faktorial(%d): error tidak dijangka: %v", k.input, err)
			}
			if hasil != k.jangkaan {
				t.Errorf("Faktorial(%d) = %d; jangkaan %d", k.input, hasil, k.jangkaan)
			}
		}
	}
}

func TestIsPalindrom(t *testing.T) {
	kes := []struct {
		input    string
		jangkaan bool
	}{
		{"katak", true},
		{"radar", true},
		{"level", true},
		{"KATAK", true},  // tidak sensitif huruf besar
		{"hello", false},
		{"golang", false},
		{"a", true},      // satu huruf
		{"", true},       // kosong dianggap palindrom
	}

	for _, k := range kes {
		t.Run(k.input, func(t *testing.T) {
			hasil := IsPalindrom(k.input)
			if hasil != k.jangkaan {
				t.Errorf("IsPalindrom(%q) = %v; jangkaan %v",
					k.input, hasil, k.jangkaan)
			}
		})
	}
}

// ==========================================
// C: TEST DENGAN TITIK APUNG (FLOAT)
// ==========================================

func TestCelsiusKeFahrenheit(t *testing.T) {
	kes := []struct {
		celsius    float64
		fahrenheit float64
	}{
		{0, 32},
		{100, 212},
		{-40, -40}, // titik persilangan!
		{37, 98.6}, // suhu badan
	}

	for _, k := range kes {
		hasil := CelsiusKeFahrenheit(k.celsius)
		// Untuk float, guna toleransi (epsilon) bukan ==
		if math.Abs(hasil-k.fahrenheit) > 0.001 {
			t.Errorf("CelsiusKeFahrenheit(%.1f) = %.3f; jangkaan %.3f",
				k.celsius, hasil, k.fahrenheit)
		}
	}
}

func TestLuasBulatan(t *testing.T) {
	kes := []struct {
		jejari   float64
		jangkaan float64
		adaError bool
	}{
		{1, math.Pi, false},
		{5, 78.53981, false},
		{0, 0, false},
		{-1, 0, true}, // error: jejari negatif
	}

	for _, k := range kes {
		hasil, err := LuasBulatan(k.jejari)
		if k.adaError {
			if err == nil {
				t.Errorf("LuasBulatan(%.1f): jangkaan error", k.jejari)
			}
		} else {
			if math.Abs(hasil-k.jangkaan) > 0.001 {
				t.Errorf("LuasBulatan(%.1f) = %.5f; jangkaan %.5f",
					k.jejari, hasil, k.jangkaan)
			}
		}
	}
}

// ==========================================
// D: TEST UNTUK FUNGSI GRED
// ==========================================

func TestDapatGred(t *testing.T) {
	kes := []struct {
		markah   int
		gred     string
		adaError bool
	}{
		{95, "A", false},
		{85, "B", false},
		{75, "C", false},
		{65, "D", false},
		{50, "E", false},
		{0, "E", false},
		{100, "A", false},
		{-1, "", true},  // error
		{101, "", true}, // error
	}

	for _, k := range kes {
		t.Run("", func(t *testing.T) {
			hasil, err := DapatGred(k.markah)
			if k.adaError {
				if err == nil {
					t.Errorf("DapatGred(%d): jangkaan error", k.markah)
				}
			} else {
				if err != nil {
					t.Errorf("DapatGred(%d): error tidak dijangka: %v", k.markah, err)
				}
				if hasil != k.gred {
					t.Errorf("DapatGred(%d) = %q; jangkaan %q", k.markah, hasil, k.gred)
				}
			}
		})
	}
}

// ==========================================
// E: TEST PURATA
// ==========================================

func TestPurata(t *testing.T) {
	t.Run("slice biasa", func(t *testing.T) {
		hasil, err := Purata([]float64{1, 2, 3, 4, 5})
		if err != nil {
			t.Fatal("Tidak jangka error:", err)
		}
		if hasil != 3.0 {
			t.Errorf("Purata = %.1f; jangkaan 3.0", hasil)
		}
	})

	t.Run("satu elemen", func(t *testing.T) {
		hasil, _ := Purata([]float64{42})
		if hasil != 42 {
			t.Errorf("Purata = %.1f; jangkaan 42", hasil)
		}
	})

	t.Run("slice kosong", func(t *testing.T) {
		_, err := Purata([]float64{})
		if err == nil {
			t.Error("Jangkaan error untuk slice kosong")
		}
	})
}

// ==========================================
// F: BENCHMARK TEST
// (ukur prestasi/kelajuan kod)
// Jalankan: go test -bench=.
// ==========================================

func BenchmarkTambah(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Tambah(100, 200)
	}
}

func BenchmarkFaktorial(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Faktorial(10)
	}
}

func BenchmarkIsPalindrom(b *testing.B) {
	for i := 0; i < b.N; i++ {
		IsPalindrom("katak")
	}
}
