package main

import (
	"reflect"
	"testing"
)

func TestGenerics(t *testing.T) {
	t.Run("Jumlah menyokong int, float64 dan jenis terbitan", func(t *testing.T) {
		type Markah int

		if got := Jumlah([]int{1, 2, 3, 4}); got != 10 {
			t.Errorf("Jumlah int = %d; jangkaan 10", got)
		}
		if got := Jumlah([]float64{1.5, 2.5}); got != 4.0 {
			t.Errorf("Jumlah float64 = %v; jangkaan 4.0", got)
		}
		if got := Jumlah([]Markah{50, 30, 20}); got != 100 {
			t.Errorf("Jumlah Markah = %d; jangkaan 100", got)
		}
	})

	t.Run("Maksimum berfungsi untuk nombor dan string", func(t *testing.T) {
		if got := Maksimum(7, 12); got != 12 {
			t.Errorf("Maksimum int = %d; jangkaan 12", got)
		}
		if got := Maksimum("beta", "alfa"); got != "beta" {
			t.Errorf("Maksimum string = %q; jangkaan beta", got)
		}
	})

	t.Run("Mengandungi menyemak kewujudan elemen", func(t *testing.T) {
		if !Mengandungi([]string{"Go", "Rust"}, "Go") {
			t.Error("jangkaan true untuk 'Go'")
		}
		if Mengandungi([]int{1, 2, 3}, 9) {
			t.Error("jangkaan false untuk 9")
		}
	})

	t.Run("Tapis dan Peta menukar slice dengan tepat", func(t *testing.T) {
		asal := []int{1, 2, 3, 4}
		genap := Tapis(asal, func(n int) bool { return n%2 == 0 })
		ganda := Peta(genap, func(n int) int { return n * 10 })

		jangkaan := []int{20, 40}
		if !reflect.DeepEqual(ganda, jangkaan) {
			t.Errorf("hasil = %v; jangkaan %v", ganda, jangkaan)
		}
	})

	t.Run("Tindanan LIFO berfungsi dengan betul", func(t *testing.T) {
		var stack Tindanan[int]
		if _, ok := stack.Keluarkan(); ok {
			t.Fatal("tindanan kosong sepatutnya memulangkan ok=false")
		}

		stack.Tolak(10)
		stack.Tolak(20)
		if stack.Panjang() != 2 {
			t.Fatalf("Panjang = %d; jangkaan 2", stack.Panjang())
		}

		v1, ok1 := stack.Keluarkan()
		v2, ok2 := stack.Keluarkan()
		if !ok1 || !ok2 || v1 != 20 || v2 != 10 {
			t.Errorf("keluaran = (%d,%v), (%d,%v); jangkaan (20,true), (10,true)", v1, ok1, v2, ok2)
		}
	})
}
