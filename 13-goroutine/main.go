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

// Fungsi biasa - cetak dengan delay
func cetakLambat(nama string, kali int) {
	for i := 1; i <= kali; i++ {
		fmt.Printf("  [%s] Bilangan %d\n", nama, i)
		time.Sleep(100 * time.Millisecond)
	}
}

// Fungsi untuk WaitGroup demo
func kerjaBerat(id int, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Printf("  Goroutine %d: mula...\n", id)
	time.Sleep(time.Duration(id*50) * time.Millisecond)
	fmt.Printf("  Goroutine %d: selesai ✅\n", id)
}

// Fungsi hantar hasil ke channel
func kira(a, b int, ch chan int) {
	time.Sleep(50 * time.Millisecond) // simulasi ringkas
	ch <- a + b
}

// Worker untuk worker pool
func pekerja(id int, kerja <-chan int, hasil chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	for nombor := range kerja {
		kuasaDua := nombor * nombor
		fmt.Printf("  Pekerja-%d: %d² = %d\n", id, nombor, kuasaDua)
		hasil <- kuasaDua
	}
}

func main() {

	// ==========================================
	// A: GOROUTINE ASAS
	// ==========================================
	fmt.Println("╔══════════════════════════════╗")
	fmt.Println("║   A: GOROUTINE ASAS          ║")
	fmt.Println("╚══════════════════════════════╝")

	// Tanpa goroutine — berurutan
	fmt.Println("\n--- Tanpa Goroutine (berurutan) ---")
	mula := time.Now()
	cetakLambat("Tugas-1", 2)
	cetakLambat("Tugas-2", 2)
	fmt.Printf("  Masa: %v\n", time.Since(mula).Round(time.Millisecond))

	// Dengan goroutine — serentak
	fmt.Println("\n--- Dengan Goroutine (serentak) ---")
	var wg sync.WaitGroup
	mula = time.Now()
	wg.Add(2)
	go func() { defer wg.Done(); cetakLambat("Tugas-A", 2) }()
	go func() { defer wg.Done(); cetakLambat("Tugas-B", 2) }()
	wg.Wait()
	fmt.Printf("  Masa: %v (lebih pantas!)\n", time.Since(mula).Round(time.Millisecond))

	// Jalankan 5 goroutine serentak
	fmt.Println("\n--- 5 Goroutine Serentak ---")
	var wg2 sync.WaitGroup
	for i := 1; i <= 5; i++ {
		wg2.Add(1)
		go kerjaBerat(i, &wg2)
	}
	wg2.Wait()
	fmt.Println("  Semua goroutine selesai!")

	// ==========================================
	// B: CHANNEL ASAS
	// ==========================================
	fmt.Println("\n╔══════════════════════════════╗")
	fmt.Println("║   B: CHANNEL ASAS            ║")
	fmt.Println("╚══════════════════════════════╝")

	// Hantar & terima satu nilai
	fmt.Println("\n--- Channel Mudah ---")
	ch := make(chan string)
	go func() {
		time.Sleep(100 * time.Millisecond)
		ch <- "Kerja selesai! 🎉"
	}()
	fmt.Println(" ", <-ch)

	// Kumpul 3 hasil serentak
	fmt.Println("\n--- Kira Serentak dengan Channel ---")
	chInt := make(chan int, 3)
	go kira(10, 20, chInt) // = 30
	go kira(5, 7, chInt)   // = 12
	go kira(3, 4, chInt)   // = 7

	jumlah := 0
	for i := 0; i < 3; i++ {
		h := <-chInt
		fmt.Printf("  Terima: %d\n", h)
		jumlah += h
	}
	fmt.Println("  Jumlah:", jumlah)

	// ==========================================
	// C: BUFFERED CHANNEL
	// ==========================================
	fmt.Println("\n╔══════════════════════════════╗")
	fmt.Println("║   C: BUFFERED CHANNEL        ║")
	fmt.Println("╚══════════════════════════════╝")

	buf := make(chan int, 3) // simpan sehingga 3 nilai
	buf <- 10
	buf <- 20
	buf <- 30
	fmt.Println("\n  Hantar 3 nilai tanpa goroutine penerima — OK (buffered)")
	fmt.Println("  Terima:", <-buf)
	fmt.Println("  Terima:", <-buf)
	fmt.Println("  Terima:", <-buf)

	// ==========================================
	// D: RANGE & CLOSE CHANNEL
	// ==========================================
	fmt.Println("\n╔══════════════════════════════╗")
	fmt.Println("║   D: RANGE & CLOSE           ║")
	fmt.Println("╚══════════════════════════════╝")

	nombor := make(chan int)
	go func() {
		for i := 1; i <= 6; i++ {
			nombor <- i
		}
		close(nombor) // wajib tutup supaya range tahu bila berhenti
	}()

	fmt.Print("\n  Terima: ")
	for n := range nombor {
		fmt.Print(n, " ")
	}
	fmt.Println("\n  Channel ditutup, loop range tamat.")

	// ==========================================
	// E: SELECT
	// ==========================================
	fmt.Println("\n╔══════════════════════════════╗")
	fmt.Println("║   E: SELECT                  ║")
	fmt.Println("╚══════════════════════════════╝")

	ch1 := make(chan string, 1)
	ch2 := make(chan string, 1)

	go func() { time.Sleep(150 * time.Millisecond); ch1 <- "dari ch1" }()
	go func() { time.Sleep(80 * time.Millisecond); ch2 <- "dari ch2" }()

	fmt.Println()
	for i := 0; i < 2; i++ {
		select {
		case msg := <-ch1:
			fmt.Println("  ✅ ch1:", msg)
		case msg := <-ch2:
			fmt.Println("  ✅ ch2:", msg)
		}
	}

	// select dengan default (non-blocking)
	fmt.Println("\n--- select + default (non-blocking) ---")
	chKosong := make(chan int, 1)

	select {
	case v := <-chKosong:
		fmt.Println("  Terima:", v)
	default:
		fmt.Println("  Channel kosong → teruskan tanpa sekat!")
	}

	chKosong <- 99
	select {
	case v := <-chKosong:
		fmt.Println("  Terima:", v)
	default:
		fmt.Println("  Kosong.")
	}

	// ==========================================
	// F: WORKER POOL (CONTOH PRAKTIKAL)
	// ==========================================
	fmt.Println("\n╔══════════════════════════════╗")
	fmt.Println("║   F: WORKER POOL             ║")
	fmt.Println("╚══════════════════════════════╝")
	fmt.Println("\n  Kira 1²..10² dengan 3 pekerja serentak:")

	kerjaChannel := make(chan int, 10)
	hasilChannel := make(chan int, 10)
	var wg3 sync.WaitGroup

	// Mulakan 3 pekerja
	for i := 1; i <= 3; i++ {
		wg3.Add(1)
		go pekerja(i, kerjaChannel, hasilChannel, &wg3)
	}

	// Hantar kerja
	for i := 1; i <= 10; i++ {
		kerjaChannel <- i
	}
	close(kerjaChannel)

	// Tutup hasil channel setelah semua pekerja selesai
	go func() {
		wg3.Wait()
		close(hasilChannel)
	}()

	// Kumpul semua hasil
	total := 0
	for h := range hasilChannel {
		total += h
	}
	fmt.Printf("\n  1²+2²+...+10² = %d\n", total)
	fmt.Println("\n✅ Goroutine & Channel — selesai dipelajari!")
}
