package kira

import (
	"errors"
	"math"
	"strings"
)

// ============================================
// FAIL: kira.go
// Ini adalah kod UTAMA yang akan kita test
// ============================================

// Tambah — jumlahkan dua nombor
func Tambah(a, b int) int {
	return a + b
}

// Tolak — tolak dua nombor
func Tolak(a, b int) int {
	return a - b
}

// Kali — darab dua nombor
func Kali(a, b int) int {
	return a * b
}

// Bahagi — bahagi dengan semakan error
func Bahagi(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("tidak boleh bahagi dengan sifar")
	}
	return a / b, nil
}

// Faktorial — kira n!
func Faktorial(n int) (int, error) {
	if n < 0 {
		return 0, errors.New("input tidak boleh negatif")
	}
	if n == 0 || n == 1 {
		return 1, nil
	}
	hasil, _ := Faktorial(n - 1)
	return n * hasil, nil
}

// IsPalindrom — semak sama ada string terbalik masih sama
func IsPalindrom(s string) bool {
	s = strings.ToLower(s)
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		if runes[i] != runes[j] {
			return false
		}
	}
	return true
}

// Celsius ke Fahrenheit
func CelsiusKeFahrenheit(c float64) float64 {
	return (c * 9 / 5) + 32
}

// Luas bulatan
func LuasBulatan(jejari float64) (float64, error) {
	if jejari < 0 {
		return 0, errors.New("jejari tidak boleh negatif")
	}
	return math.Pi * jejari * jejari, nil
}

// Gred berdasarkan markah
func DapatGred(markah int) (string, error) {
	if markah < 0 || markah > 100 {
		return "", errors.New("markah mestilah antara 0 dan 100")
	}
	switch {
	case markah >= 90:
		return "A", nil
	case markah >= 80:
		return "B", nil
	case markah >= 70:
		return "C", nil
	case markah >= 60:
		return "D", nil
	default:
		return "E", nil
	}
}

// Purata — kira purata slice nombor
func Purata(nombor []float64) (float64, error) {
	if len(nombor) == 0 {
		return 0, errors.New("slice tidak boleh kosong")
	}
	jumlah := 0.0
	for _, n := range nombor {
		jumlah += n
	}
	return jumlah / float64(len(nombor)), nil
}
