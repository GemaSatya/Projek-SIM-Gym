package main

import (
	"context"
	"encoding/json"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/GemaSatya/ProjectSimGym/backend/config"
	"github.com/GemaSatya/ProjectSimGym/backend/handlers"
	"github.com/GemaSatya/ProjectSimGym/backend/middleware"
	"github.com/GemaSatya/ProjectSimGym/backend/repositories"
	"github.com/GemaSatya/ProjectSimGym/backend/services"
)

func main() {
	db, err := config.ConnectDB()
	if err != nil {
		log.Printf("gagal menghubungkan ke database MySQL: %v", err)
		return
	}
	defer db.Close()

	repository := repositories.New(db)
	authService := services.NewAuthService(repository)
	anggotaService := services.NewAnggotaService(repository)
	pembayaranService := services.NewPembayaranService(db)
	authHandler := handlers.NewAuthHandler(
		authService,
		strings.EqualFold(os.Getenv("COOKIE_SECURE"), "true"),
	)
	anggotaHandler := handlers.NewAnggotaHandler(anggotaService)
	pendaftaranHandler := handlers.NewPendaftaranHandler(pembayaranService)
	pembayaranHandler := handlers.NewPembayaranHandler(pembayaranService)
	perpanjanganHandler := handlers.NewPerpanjanganHandler(pembayaranService)
	pembayaranHarianHandler := handlers.NewPembayaranHarianHandler(pembayaranService)
	peraturanService := services.NewPeraturanService(repository)
	alatService := services.NewAlatService(repository)
	pelanggaranService := services.NewPelanggaranService(repository)
	keuanganService := services.NewKeuanganService(repository)
	laporanService := services.NewLaporanService(repository)
	promosiService := services.NewPromosiService(repository)
	penggunaService := services.NewPenggunaService(repository)
	pengaturanService := services.NewPengaturanService(db)
	peraturanHandler := handlers.NewPeraturanHandler(peraturanService)
	alatHandler := handlers.NewAlatHandler(alatService)
	pelanggaranHandler := handlers.NewPelanggaranHandler(pelanggaranService)
	keuanganHandler := handlers.NewKeuanganHandler(keuanganService)
	laporanHandler := handlers.NewLaporanHandler(laporanService)
	promosiHandler := handlers.NewPromosiHandler(promosiService)
	penggunaHandler := handlers.NewPenggunaHandler(penggunaService, authService)
	pengaturanHandler := handlers.NewPengaturanHandler(pengaturanService)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()

		status := http.StatusOK
		response := map[string]string{
			"status":   "ok",
			"database": "connected",
		}
		if err := db.PingContext(ctx); err != nil {
			status = http.StatusServiceUnavailable
			response = map[string]string{
				"status":   "error",
				"database": "unavailable",
			}
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(status)
		if err := json.NewEncoder(w).Encode(response); err != nil {
			log.Printf("gagal mengirim response health: %v", err)
		}
	})
	mux.HandleFunc("POST /api/login", authHandler.Login)
	mux.Handle("GET /api/session", middleware.RequireAuth(authService, http.HandlerFunc(authHandler.Session)))
	mux.HandleFunc("POST /api/logout", authHandler.Logout)
	mux.Handle("GET /api/anggota", middleware.RequireAuth(authService, http.HandlerFunc(anggotaHandler.List)))
	mux.Handle("GET /api/anggota/{id}", middleware.RequireAuth(authService, http.HandlerFunc(anggotaHandler.GetByID)))
	mux.Handle("GET /api/anggota/{id}/status", middleware.RequireAuth(authService, http.HandlerFunc(anggotaHandler.GetStatus)))
	mux.Handle("POST /api/anggota/{id}/kunjungan", middleware.RequireAuth(authService, http.HandlerFunc(anggotaHandler.CatatKunjungan)))
	mux.Handle("POST /api/anggota/{id}/perpanjangan", middleware.RequireAuth(authService, http.HandlerFunc(perpanjanganHandler.Perpanjang)))
	mux.Handle("GET /api/paket", middleware.RequireAuth(authService, http.HandlerFunc(pendaftaranHandler.ListPaket)))
	mux.Handle("GET /api/promosi", middleware.RequireAuth(authService, http.HandlerFunc(pendaftaranHandler.ListPromosi)))
	mux.Handle("GET /api/pengaturan/pembayaran", middleware.RequireAuth(authService, http.HandlerFunc(pendaftaranHandler.GetPengaturan)))
	mux.Handle("POST /api/anggota", middleware.RequireAuth(authService, http.HandlerFunc(pendaftaranHandler.Daftarkan)))
	mux.Handle("POST /api/anggota/harian", middleware.RequireAuth(authService, http.HandlerFunc(pembayaranHarianHandler.Daftar)))
	mux.Handle("POST /api/anggota/{id}/harian", middleware.RequireAuth(authService, http.HandlerFunc(pembayaranHarianHandler.Bayar)))
	mux.Handle("GET /api/pembayaran", middleware.RequireAuth(authService, http.HandlerFunc(pembayaranHandler.List)))
	mux.Handle("GET /api/pembayaran/{id}", middleware.RequireAuth(authService, http.HandlerFunc(pembayaranHandler.GetByID)))
	mux.HandleFunc("GET /api/peraturan", peraturanHandler.ListAktif)
	mux.HandleFunc("GET /api/alat", alatHandler.ListAktif)
	mux.Handle("GET /api/admin/peraturan", middleware.RequireRole(authService, "pemilik", http.HandlerFunc(peraturanHandler.ListSemua)))
	mux.Handle("POST /api/peraturan", middleware.RequireRole(authService, "pemilik", http.HandlerFunc(peraturanHandler.Create)))
	mux.Handle("PUT /api/peraturan/{id}", middleware.RequireRole(authService, "pemilik", http.HandlerFunc(peraturanHandler.Update)))
	mux.Handle("GET /api/admin/alat", middleware.RequireRole(authService, "pemilik", http.HandlerFunc(alatHandler.ListSemua)))
	mux.Handle("POST /api/alat", middleware.RequireRole(authService, "pemilik", http.HandlerFunc(alatHandler.Create)))
	mux.Handle("PUT /api/alat/{id}", middleware.RequireRole(authService, "pemilik", http.HandlerFunc(alatHandler.Update)))
	mux.Handle("GET /api/pelanggaran", middleware.RequireAuth(authService, http.HandlerFunc(pelanggaranHandler.List)))
	mux.Handle("POST /api/pelanggaran", middleware.RequireAuth(authService, http.HandlerFunc(pelanggaranHandler.Create)))
	mux.Handle("GET /api/keuangan", middleware.RequireRole(authService, "pemilik", http.HandlerFunc(keuanganHandler.List)))
	mux.Handle("POST /api/keuangan", middleware.RequireRole(authService, "pemilik", http.HandlerFunc(keuanganHandler.CreateManual)))
	mux.Handle("GET /api/laporan", middleware.RequireRole(authService, "pemilik", http.HandlerFunc(laporanHandler.Get)))
	mux.Handle("GET /api/pengguna", middleware.RequireRole(authService, "pemilik", http.HandlerFunc(penggunaHandler.List)))
	mux.Handle("POST /api/pengguna", middleware.RequireRole(authService, "pemilik", http.HandlerFunc(penggunaHandler.Create)))
	mux.Handle("PUT /api/pengguna/{id}", middleware.RequireRole(authService, "pemilik", http.HandlerFunc(penggunaHandler.Update)))
	mux.Handle("GET /api/pengaturan", middleware.RequireRole(authService, "pemilik", http.HandlerFunc(pengaturanHandler.Get)))
	mux.Handle("PUT /api/pengaturan", middleware.RequireRole(authService, "pemilik", http.HandlerFunc(pengaturanHandler.Update)))
	mux.Handle("GET /api/promosi/manage", middleware.RequireRole(authService, "pemilik", http.HandlerFunc(promosiHandler.List)))
	mux.Handle("POST /api/promosi", middleware.RequireRole(authService, "pemilik", http.HandlerFunc(promosiHandler.Create)))
	mux.Handle("PUT /api/promosi/{id}", middleware.RequireRole(authService, "pemilik", http.HandlerFunc(promosiHandler.Update)))

	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}
	portNumber, err := strconv.Atoi(port)
	if err != nil || portNumber < 1 || portNumber > 65535 {
		log.Printf("SERVER_PORT harus berupa angka antara 1 dan 65535")
		return
	}

	allowedOrigins := os.Getenv("FRONTEND_ORIGINS")
	if allowedOrigins == "" {
		allowedOrigins = "http://localhost:5500,http://127.0.0.1:5500"
	}

	server := &http.Server{
		Addr:              net.JoinHostPort("", port),
		Handler:           middleware.CORS(strings.Split(allowedOrigins, ","), mux),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("server berjalan di http://localhost:%s", port)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Printf("server berhenti karena error: %v", err)
	}
}
