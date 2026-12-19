package main

import (
	"cmp"
	"fmt"
)

// ==================================================
// TOPIK 17: GENERICS (TYPE PARAMETERS)
// ==================================================
// Generics membolehkan kita menulis fungsi dan struktur data
// yang boleh menerima pelbagai jenis (type) tanpa mengorbankan
// keselamatan jenis (type safety).

// 1. Kekangan (Constraint) tersuai menggunakan union jenis.
// Tanda ~ membenarkan jenis terbitan (underlying type), contoh: type Markah int
type Nombor interface {
	~int | ~int64 | ~float64
}

// Jumlah mengira jumlah semua elemen dalam slice bagi sebarang jenis Nombor
func Jumlah[T Nombor](senarai []T) T {
	var jumlah T
	for _, nilai := range senarai {
		jumlah += nilai
	}
	return jumlah
}

// 2. Menggunakan constraint standard library: cmp.Ordered
// (menyokong <, <=, >, >= seperti int, float64, string)
func Maksimum[T cmp.Ordered](a, b T) T {
	if a > b {
		return a
	}
	return b
}

// 3. Constraint `comparable` (menyokong == dan !=, sesuai untuk kunci map atau carian)
func Mengandungi[T comparable](senarai []T, sasaran T) bool {
	for _, item := range senarai {
		if item == sasaran {
			return true
		}
	}
	return false
}

// 4. Fungsi generik dengan dua parameter jenis (T dan U)
func Peta[T, U any](senarai []T, ubah func(T) U) []U {
	hasil := make([]U, len(senarai))
	for i, item := range senarai {
		hasil[i] = ubah(item)
	}
	return hasil
}

func Tapis[T any](senarai []T, syarat func(T) bool) []T {
	var hasil []T
	for _, item := range senarai {
		if syarat(item) {
			hasil = append(hasil, item)
		}
	}
	return hasil
}

// 5. Struct Generik: Tindanan (Stack) LIFO
type Tindanan[T any] struct {
	item []T
}

func (t *Tindanan[T]) Tolak(nilai T) {
	t.item = append(t.item, nilai)
}

func (t *Tindanan[T]) Keluarkan() (T, bool) {
	if len(t.item) == 0 {
		var kosong T // nilai sifar (zero value) bagi T
		return kosong, false
	}
	indeksAkhir := len(t.item) - 1
	nilai := t.item[indeksAkhir]
	t.item = t.item[:indeksAkhir]
	return nilai, true
}

func (t *Tindanan[T]) Panjang() int {
	return len(t.item)
}

func main() {
	// 1. Jumlah untuk int dan float64
	fmt.Println("Jumlah int:", Jumlah([]int{10, 20, 30}))
	fmt.Println("Jumlah float64:", Jumlah([]float64{1.5, 2.5, 3.0}))

	// 2. Maksimum dengan cmp.Ordered
	fmt.Println("Maksimum int:", Maksimum(42, 99))
	fmt.Println("Maksimum string:", Maksimum("apel", "oren"))

	// 3. Mengandungi dengan comparable
	fmt.Println("Ada 'Go'?:", Mengandungi([]string{"Python", "Go", "Rust"}, "Go"))

	// 4. Peta & Tapis
	nombor := []int{1, 2, 3, 4, 5}
	genap := Tapis(nombor, func(n int) bool { return n%2 == 0 })
	teks := Peta(genap, func(n int) string { return fmt.Sprintf("No-%d", n) })
	fmt.Println("Genap sebagai teks:", teks)

	// 5. Struct Generik Tindanan[string]
	var t Tindanan[string]
	t.Tolak("pertama")
	t.Tolak("kedua")
	for t.Panjang() > 0 {
		val, _ := t.Keluarkan()
		fmt.Println("Keluar dari tindanan:", val)
	}
}
