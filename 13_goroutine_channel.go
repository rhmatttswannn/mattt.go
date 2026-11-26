package main

import (
	"fmt"
	"sync"
	"time"
)

// ============================================
// TOPIK 13: GOROUTINE & CHANNEL
// ============================================
// Ini adalah CIRI UTAMA yang membuat Go istimewa!
// Goroutine = fungsi yang berjalan SERENTAK (concurrent)
// Channel   = "paip" untuk hantar data antara goroutine

// ==========================================
// BAHAGIAN A: GOROUTINE ASAS
// ==========================================

func cetakLambat(nama string, kali int) {
	for i := 1; i <= kali; i++ {
		fmt.Printf("[%s] Bilangan %d\n", nama, i)
		time.Sleep(100 * time.Millisecond) // simulasi kerja lambat
	}
}

func kerjaBerat(id int, wg *sync.WaitGroup) {
	defer wg.Done() // beritahu WaitGroup bila selesai
	fmt.Printf("Goroutine %d: mula kerja...\n", id)
	time.Sleep(time.Duration(id*100) * time.Millisecond)
	fmt.Printf("Goroutine %d: selesai! ✅\n", id)
}

// ==========================================
// BAHAGIAN B: CHANNEL
// ==========================================

// Fungsi hantar data melalui channel
func hasilKira(a, b int, ch chan int) {
	masa := time.Duration(b*50) * time.Millisecond
	time.Sleep(masa) // simulasi pengiraan lambat
	ch <- a + b      // hantar hasil ke channel
}

// Generator - hasilkan nombor secara berterusan
func generator(mula, akhir int, ch chan int) {
	for i := mula; i <= akhir; i++ {
		ch <- i
	}
	close(ch) // tutup channel bila selesai
}

// Worker - terima kerja dan pulangkan hasil
func pekerja(id int, kerja <-chan int, hasil chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	for nombor := range kerja {
		hasilKira := nombor * nombor // kira kuasa dua
		fmt.Printf("  Pekerja %d: %d² = %d\n", id, nombor, hasilKira)
		hasil <- hasilKira
	}
}

func main() {
	// ==========================================
	// BAHAGIAN A: GOROUTINE ASAS
	// ==========================================
	fmt.Println("╔══════════════════════════════╗")
	fmt.Println("║   A: GOROUTINE ASAS          ║")
	fmt.Println("╚══════════════════════════════╝")

	// Tanpa goroutine - berjalan satu demi satu (berurutan)
	fmt.Println("\n--- Tanpa Goroutine (berurutan) ---")
	mula := time.Now()
	cetakLambat("Tugas-1", 2)
	cetakLambat("Tugas-2", 2)
	fmt.Printf("Masa diambil: %v\n", time.Since(mula).Round(time.Millisecond))

	// Dengan goroutine - berjalan SERENTAK
	fmt.Println("\n--- Dengan Goroutine (serentak) ---")
	var wg sync.WaitGroup // WaitGroup untuk tunggu semua goroutine selesai

	mula = time.Now()
	wg.Add(2) // beritahu ada 2 goroutine nak tunggu
	go func() {
		defer wg.Done()
		cetakLambat("Tugas-A", 2)
	}()
	go func() {
		defer wg.Done()
		cetakLambat("Tugas-B", 2)
	}()
	wg.Wait() // tunggu kedua-dua selesai
	fmt.Printf("Masa diambil: %v (lebih pantas!)\n", time.Since(mula).Round(time.Millisecond))

	// Jalankan banyak goroutine
	fmt.Println("\n--- 5 Goroutine Serentak ---")
	var wg2 sync.WaitGroup
	for i := 1; i <= 5; i++ {
		wg2.Add(1)
		go kerjaBerat(i, &wg2)
	}
	wg2.Wait()
	fmt.Println("Semua goroutine selesai!")

	// ==========================================
	// BAHAGIAN B: CHANNEL ASAS
	// ==========================================
	fmt.Println("\n╔══════════════════════════════╗")
	fmt.Println("║   B: CHANNEL ASAS            ║")
	fmt.Println("╚══════════════════════════════╝")

	// Channel untuk hantar satu nilai
	fmt.Println("\n--- Channel Mudah ---")
	ch := make(chan string)

	go func() {
		fmt.Println("  [goroutine] Sedang proses...")
		time.Sleep(200 * time.Millisecond)
		ch <- "Kerja selesai! 🎉" // hantar ke channel
	}()

	mesej := <-ch // tunggu dan terima dari channel
	fmt.Println("  [utama] Terima:", mesej)

	// Channel untuk hantar banyak hasil pengiraan
	fmt.Println("\n--- Kira Serentak dengan Channel ---")
	chHasil := make(chan int, 3) // buffered channel (boleh simpan 3 nilai)

	go hasilKira(10, 20, chHasil)
	go hasilKira(5, 7, chHasil)
	go hasilKira(100, 200, chHasil)

	// Tunggu dan kumpul semua 3 hasil
	jumlah := 0
	for i := 0; i < 3; i++ {
		hasil := <-chHasil
		fmt.Printf("  Terima hasil: %d\n", hasil)
		jumlah += hasil
	}
	fmt.Println("  Jumlah semua:", jumlah)

	// ==========================================
	// BAHAGIAN C: BUFFERED CHANNEL
	// ==========================================
	fmt.Println("\n╔══════════════════════════════╗")
	fmt.Println("║   C: BUFFERED CHANNEL        ║")
	fmt.Println("╚══════════════════════════════╝")

	fmt.Println("\n--- Unbuffered vs Buffered ---")

	// Buffered channel - boleh simpan nilai tanpa penerima segera
	buffered := make(chan int, 5)
	buffered <- 10
	buffered <- 20
	buffered <- 30
	fmt.Println("  Hantar 3 nilai tanpa goroutine penerima - OK sebab buffered!")
	fmt.Println("  Terima:", <-buffered)
	fmt.Println("  Terima:", <-buffered)
	fmt.Println("  Terima:", <-buffered)

	// ==========================================
	// BAHAGIAN D: RANGE & CLOSE CHANNEL
	// ==========================================
	fmt.Println("\n╔══════════════════════════════╗")
	fmt.Println("║   D: RANGE & CLOSE           ║")
	fmt.Println("╚══════════════════════════════╝")

	fmt.Println("\n--- Loop dengan Range pada Channel ---")
	nombor := make(chan int)

	go generator(1, 7, nombor) // hasilkan nombor 1-7 dalam goroutine

	for n := range nombor { // terima sehingga channel ditutup
		fmt.Printf("  Terima: %d\n", n)
	}
	fmt.Println("  Channel ditutup, loop tamat.")

	// ==========================================
	// BAHAGIAN E: SELECT (PILIH CHANNEL)
	// ==========================================
	fmt.Println("\n╔══════════════════════════════╗")
	fmt.Println("║   E: SELECT                  ║")
	fmt.Println("╚══════════════════════════════╝")

	fmt.Println("\n--- select: Tunggu Siapa Siap Dulu ---")
	ch1 := make(chan string)
	ch2 := make(chan string)

	go func() {
		time.Sleep(150 * time.Millisecond)
		ch1 <- "Hasil dari ch1"
	}()
	go func() {
		time.Sleep(80 * time.Millisecond)
		ch2 <- "Hasil dari ch2"
	}()

	// select pilih channel yang siap dahulu
	for i := 0; i < 2; i++ {
		select {
		case msg1 := <-ch1:
			fmt.Println("  ✅ ch1 siap:", msg1)
		case msg2 := <-ch2:
			fmt.Println("  ✅ ch2 siap:", msg2)
		}
	}

	// select dengan default (tidak menyekat)
	fmt.Println("\n--- select dengan default (non-blocking) ---")
	chKosong := make(chan int, 1)

	select {
	case nilai := <-chKosong:
		fmt.Println("  Terima:", nilai)
	default:
		fmt.Println("  Channel kosong, teruskan tanpa tunggu!")
	}

	chKosong <- 42
	select {
	case nilai := <-chKosong:
		fmt.Println("  Terima:", nilai)
	default:
		fmt.Println("  Channel kosong.")
	}

	// ==========================================
	// BAHAGIAN F: WORKER POOL (CONTOH PRAKTIKAL)
	// ==========================================
	fmt.Println("\n╔══════════════════════════════╗")
	fmt.Println("║   F: WORKER POOL             ║")
	fmt.Println("╚══════════════════════════════╝")
	fmt.Println("\nKira kuasa dua 1-10 menggunakan 3 pekerja serentak:")

	kerjaChannel := make(chan int, 10)
	hasilChannel := make(chan int, 10)
	var wg3 sync.WaitGroup

	// Mulakan 3 pekerja
	for i := 1; i <= 3; i++ {
		wg3.Add(1)
		go pekerja(i, kerjaChannel, hasilChannel, &wg3)
	}

	// Hantar kerja (nombor 1-10)
	for i := 1; i <= 10; i++ {
		kerjaChannel <- i
	}
	close(kerjaChannel) // tutup bila semua kerja dihantar

	// Tunggu semua pekerja selesai, lalu tutup channel hasil
	go func() {
		wg3.Wait()
		close(hasilChannel)
	}()

	// Kumpul semua hasil
	jumlahAkhir := 0
	for h := range hasilChannel {
		jumlahAkhir += h
	}
	fmt.Printf("\nJumlah semua kuasa dua (1²+2²+...+10²) = %d\n", jumlahAkhir)
	fmt.Println("\n✅ Goroutine & Channel selesai dipelajari!")
}
