package repositories

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/GemaSatya/ProjectSimGym/backend/config"
)

func TestReadRepositoriesAgainstMySQL(t *testing.T) {
	if os.Getenv("RUN_DB_INTEGRATION_TESTS") != "1" {
		t.Skip("set RUN_DB_INTEGRATION_TESTS=1 untuk menjalankan pengujian MySQL")
	}

	db, err := config.ConnectDB()
	if err != nil {
		t.Fatalf("connect MySQL: %v", err)
	}
	defer db.Close()

	repository := New(db)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	tests := []struct {
		name string
		run  func() error
	}{
		{
			name: "daftar anggota dengan keanggotaan terbaru",
			run: func() error {
				_, err := repository.ListAnggota(ctx, "")
				return err
			},
		},
		{
			name: "paket aktif",
			run: func() error {
				_, err := repository.ListPaketAktif(ctx)
				return err
			},
		},
		{
			name: "promosi aktif",
			run: func() error {
				_, err := repository.ListPromosiAktif(ctx, time.Now())
				return err
			},
		},
		{
			name: "peraturan aktif",
			run: func() error {
				_, err := repository.ListPeraturanAktif(ctx)
				return err
			},
		},
		{
			name: "panduan alat aktif",
			run: func() error {
				_, err := repository.ListAlatAktif(ctx)
				return err
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := test.run(); err != nil {
				t.Fatalf("query MySQL: %v", err)
			}
		})
	}
}
