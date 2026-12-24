package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// ==================================================
// TOPIK 18: WORKER POOL & KONKURENSI TERKAWAL
// ==================================================
// Worker Pool mengehadkan bilangan goroutine yang berjalan serentak
// supaya CPU/memori tidak terbeban apabila memproses ribuan tugasan.
// Gabungan: Channel + sync.WaitGroup + context.Context.

// Tugasan mewakili satu unit kerja yang perlu diproses
type Tugasan struct {
	ID    int
	Nilai int
}

// Hasil mewakili keputusan pemprosesan satu Tugasan
type Hasil struct {
	TugasanID int
	Keluaran  int
	Ralat     error
}

// JalankanWorkerPool memproses senarai tugasan menggunakan `bilWorker` goroutine serentak.
// Jika `ctx` dibatalkan/tamat tempoh, worker akan berhenti dengan bersih.
func JalankanWorkerPool(
	ctx context.Context,
	bilWorker int,
	senaraiTugasan []Tugasan,
	proses func(context.Context, Tugasan) (int, error),
) []Hasil {
	if bilWorker <= 0 {
		bilWorker = 1
	}

	kerjaCh := make(chan Tugasan)
	hasilCh := make(chan Hasil, len(senaraiTugasan))

	var wg sync.WaitGroup

	// 1. Lancarkan sejumlah `bilWorker` goroutine pekerja
	for w := 1; w <= bilWorker; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case tugas, masihAda := <-kerjaCh:
					if !masihAda {
						return
					}
					keluaran, err := proses(ctx, tugas)
					hasilCh <- Hasil{
						TugasanID: tugas.ID,
						Keluaran:  keluaran,
						Ralat:     err,
					}
				}
			}
		}()
	}

	// 2. Hantar tugasan ke `kerjaCh` dalam goroutine berasingan
	go func() {
		defer close(kerjaCh)
		for _, t := range senaraiTugasan {
			select {
			case <-ctx.Done():
				return
			case kerjaCh <- t:
			}
		}
	}()

	// 3. Tutup `hasilCh` selepas semua worker selesai
	go func() {
		wg.Wait()
		close(hasilCh)
	}()

	// 4. Kumpul semua hasil
	var semuaHasil []Hasil
	for h := range hasilCh {
		semuaHasil = append(semuaHasil, h)
	}
	return semuaHasil
}

func main() {
	// Sediakan 8 tugasan
	var senarai []Tugasan
	for i := 1; i <= 8; i++ {
		senarai = append(senarai, Tugasan{ID: i, Nilai: i * 10})
	}

	ctx, batal := context.WithTimeout(context.Background(), 2*time.Second)
	defer batal()

	mula := time.Now()
	// Jalankan dengan hanya 3 worker serentak
	keputusan := JalankanWorkerPool(ctx, 3, senarai, func(ctx context.Context, t Tugasan) (int, error) {
		select {
		case <-time.After(100 * time.Millisecond): // simulasi kerja
			return t.Nilai * 2, nil
		case <-ctx.Done():
			return 0, ctx.Err()
		}
	})

	fmt.Printf("Selesai %d tugasan dalam %v:\n", len(keputusan), time.Since(mula).Round(time.Millisecond))
	for _, h := range keputusan {
		fmt.Printf("  Tugasan #%d -> Keluaran: %d (Ralat: %v)\n", h.TugasanID, h.Keluaran, h.Ralat)
	}
}
