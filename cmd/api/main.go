package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"sim-akademik/config"
	"sim-akademik/handlers"
	"sim-akademik/middleware"
	"sim-akademik/utils"
)

func main() {
	cfg := config.Load()

	db, err := config.ConnectDB(cfg.DBDSN)
	if err != nil {
		log.Fatalf("Database error: %v", err)
	}
	defer db.Close()
	log.Println("Koneksi MySQL berhasil.")

	if cfg.AutoMigrate {
		if err := config.MigrateDB(db); err != nil {
			log.Fatalf("Auto-migrate error: %v", err)
		}
		log.Println("Skema tabel terverifikasi.")
	}

	if cfg.AutoSeed {
		if err := config.SeedDB(db); err != nil {
			log.Printf("Peringatan auto-seed: %v", err)
		}
	}

	blacklist := utils.NewTokenBlacklist()
	authMW := &middleware.AuthMiddleware{
		JWTSecret: cfg.JWTSecret,
		Blacklist: blacklist,
	}

	authHandler := &handlers.AuthHandler{
		DB:              db,
		JWTSecret:       cfg.JWTSecret,
		JWTExpiresHours: cfg.JWTExpiresHours,
		Blacklist:       blacklist,
	}
	dashboardHandler := &handlers.DashboardHandler{DB: db}
	mahasiswaHandler := &handlers.MahasiswaHandler{DB: db}
	dosenHandler := &handlers.DosenHandler{DB: db}
	stafHandler := &handlers.StafHandler{DB: db}
	searchHandler := &handlers.SearchHandler{DB: db}

	mux := http.NewServeMux()

	// Health check
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		utils.WriteSuccess(w, http.StatusOK, "SIM-Akademik API berjalan normal.", map[string]string{
			"status": "ok",
		})
	})

	// Auth (Public)
	mux.HandleFunc("POST /api/auth/register", authHandler.Register)
	mux.HandleFunc("POST /api/auth/login", authHandler.Login)

	// Auth (Protected)
	mux.HandleFunc("POST /api/auth/logout", authMW.RequireAuth(authHandler.Logout))
	mux.HandleFunc("GET /api/auth/me", authMW.RequireAuth(authHandler.Me))
	mux.HandleFunc("PUT /api/auth/profile", authMW.RequireAuth(authHandler.UpdateProfile))
	mux.HandleFunc("PUT /api/auth/password", authMW.RequireAuth(authHandler.UpdatePassword))

	// Dashboard & Search (Protected)
	mux.HandleFunc("GET /api/dashboard/summary", authMW.RequireAuth(dashboardHandler.Summary))
	mux.HandleFunc("GET /api/search", authMW.RequireAuth(searchHandler.GlobalSearch))

	// Mahasiswa CRUD (Protected)
	mux.HandleFunc("GET /api/mahasiswa", authMW.RequireAuth(mahasiswaHandler.List))
	mux.HandleFunc("POST /api/mahasiswa", authMW.RequireAuth(mahasiswaHandler.Create))
	mux.HandleFunc("GET /api/mahasiswa/{id}", authMW.RequireAuth(mahasiswaHandler.GetByID))
	mux.HandleFunc("PUT /api/mahasiswa/{id}", authMW.RequireAuth(mahasiswaHandler.Update))
	mux.HandleFunc("DELETE /api/mahasiswa/{id}", authMW.RequireAuth(mahasiswaHandler.Delete))

	// Dosen CRUD (Protected)
	mux.HandleFunc("GET /api/dosen", authMW.RequireAuth(dosenHandler.List))
	mux.HandleFunc("POST /api/dosen", authMW.RequireAuth(dosenHandler.Create))
	mux.HandleFunc("GET /api/dosen/{id}", authMW.RequireAuth(dosenHandler.GetByID))
	mux.HandleFunc("PUT /api/dosen/{id}", authMW.RequireAuth(dosenHandler.Update))
	mux.HandleFunc("DELETE /api/dosen/{id}", authMW.RequireAuth(dosenHandler.Delete))

	// Staf Administrasi CRUD (Protected)
	mux.HandleFunc("GET /api/staf", authMW.RequireAuth(stafHandler.List))
	mux.HandleFunc("POST /api/staf", authMW.RequireAuth(stafHandler.Create))
	mux.HandleFunc("GET /api/staf/{id}", authMW.RequireAuth(stafHandler.GetByID))
	mux.HandleFunc("PUT /api/staf/{id}", authMW.RequireAuth(stafHandler.Update))
	mux.HandleFunc("DELETE /api/staf/{id}", authMW.RequireAuth(stafHandler.Delete))

	handler := middleware.CORS(cfg.CORSOrigin, mux)

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Printf("Server API berjalan di http://localhost:%s", cfg.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server gagal berjalan: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Mematikan server API...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Printf("Shutdown error: %v", err)
	}
}

