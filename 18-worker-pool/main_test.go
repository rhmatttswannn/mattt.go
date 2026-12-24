package main

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func TestWorkerPool(t *testing.T) {
	t.Run("Memproses semua tugasan dengan had worker serentak", func(t *testing.T) {
		var senarai []Tugasan
		for i := 1; i <= 10; i++ {
			senarai = append(senarai, Tugasan{ID: i, Nilai: i})
		}

		var aktif atomic.Int32
		var maksAktif atomic.Int32
		const hadWorker = 3

		hasil := JalankanWorkerPool(context.Background(), hadWorker, senarai, func(ctx context.Context, tg Tugasan) (int, error) {
			semasa := aktif.Add(1)
			for {
				lama := maksAktif.Load()
				if semasa <= lama || maksAktif.CompareAndSwap(lama, semasa) {
					break
				}
			}
			time.Sleep(15 * time.Millisecond)
			aktif.Add(-1)
			return tg.Nilai * tg.Nilai, nil
		})

		if len(hasil) != 10 {
			t.Fatalf("jumlah hasil = %d; jangkaan 10", len(hasil))
		}
		if maksAktif.Load() > hadWorker {
			t.Errorf("worker serentak maksimum = %d; melebihi had %d", maksAktif.Load(), hadWorker)
		}

		jumlahKeluaran := 0
		for _, h := range hasil {
			if h.Ralat != nil {
				t.Fatalf("tugasan %d gagal: %v", h.TugasanID, h.Ralat)
			}
			jumlahKeluaran += h.Keluaran
		}
		// 1^2 + 2^2 + ... + 10^2 = 385
		if jumlahKeluaran != 385 {
			t.Errorf("jumlah keluaran = %d; jangkaan 385", jumlahKeluaran)
		}
	})

	t.Run("Berhenti awal apabila context tamat tempoh", func(t *testing.T) {
		var senarai []Tugasan
		for i := 1; i <= 10; i++ {
			senarai = append(senarai, Tugasan{ID: i, Nilai: i})
		}

		ctx, batal := context.WithTimeout(context.Background(), 30*time.Millisecond)
		defer batal()

		hasil := JalankanWorkerPool(ctx, 2, senarai, func(ctx context.Context, tg Tugasan) (int, error) {
			select {
			case <-time.After(200 * time.Millisecond):
				return tg.Nilai, nil
			case <-ctx.Done():
				return 0, ctx.Err()
			}
		})

		if len(hasil) == 10 {
			t.Errorf("jangkaan berhenti awal akibat timeout, tetapi semua 10 tugasan siap")
		}
		for _, h := range hasil {
			if h.Ralat != nil && !errors.Is(h.Ralat, context.DeadlineExceeded) {
				t.Errorf("ralat tidak dijangka: %v", h.Ralat)
			}
		}
	})
}
