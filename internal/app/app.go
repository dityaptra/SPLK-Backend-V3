// Package app mengatur inisialisasi aplikasi, dependensi, dan pembuatan router Gin.
package app

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"splk-backend/internal/akademik"
	"splk-backend/internal/am"
	"splk-backend/internal/auth"
	"splk-backend/internal/config"
	"splk-backend/internal/dashboard"
	"splk-backend/internal/dokumen"
	"splk-backend/internal/jurnal"
	"splk-backend/internal/kkn"
	"splk-backend/internal/logaktivitas"
	"splk-backend/internal/logbook"
	"splk-backend/internal/middleware"
	"splk-backend/internal/pendaftaran"
	"splk-backend/internal/pengaturan"
	"splk-backend/internal/pengumuman"
	"splk-backend/internal/penilaian"
	"splk-backend/internal/periode"
	"splk-backend/internal/platform/clock"
	"splk-backend/internal/platform/storage"
	"splk-backend/internal/spd"
	"splk-backend/internal/tempat"
	"splk-backend/internal/user"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	_ "splk-backend/docs"
)

// NewRouter membuat instance router Gin dengan seluruh middleware dasar dan rute modul terpasang.
func NewRouter(cfg *config.Config, pool *pgxpool.Pool, logger *slog.Logger) *gin.Engine {
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	// 1. Pasang middleware dasar dan hardening keamanan (ARCHITECTURE.md & Tahap 13)
	router.Use(
		middleware.RequestID(),
		middleware.Logger(logger),
		middleware.Recovery(logger),
		middleware.CORS(cfg.CORSAllowedOrigins),
		middleware.SecurityHeaders(),
		middleware.BodySizeLimit(int64(cfg.MaxUploadMB)*1024*1024),
	)

	// 2. Route infrastruktur: /health dan /swagger (hanya development)
	router.GET("/health", HealthHandler(pool))
	if cfg.AppEnv == "development" {
		router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	}

	// 3. Setup Clock dan Platform Dependencies
	loc := cfg.AppTimezone
	if loc == nil {
		loc = time.UTC
	}
	clk := clock.NewRealClock(loc)

	// 4. Inisialisasi Repositories dan Resolvers
	authRepo := auth.NewRepository()
	profileResolver := user.NewProfileResolver()
	userRepo := user.NewRepository()
	akademikRepo := akademik.NewRepository()
	tempatRepo := tempat.NewRepository()
	periodeRepo := periode.NewRepository()
	pendaftaranRepo := pendaftaran.NewRepository()

	// Adapter untuk ActivityLogger periode
	actLogger := &activityLoggerAdapter{authRepo: authRepo, pool: pool}

	// 5. Inisialisasi Storage, Services, dan Validator Eksternal
	st, err := storage.NewLocalStorage(cfg.UploadDir)
	if err != nil {
		logger.Error("gagal inisialisasi storage lokal", "err", err)
	}

	// ASUMSI: A1 - validasi KRS di-stub
	krsValidator := pendaftaran.NewStubKRSValidator()
	// ASUMSI: A2 - validasi eligibilitas di-stub
	eligChecker := pendaftaran.NewStubEligibilityChecker()
	accessSvc := pendaftaran.NewAccessService(pool, pendaftaranRepo)

	dokumenRepo := dokumen.NewRepository()
	kknRepo := kkn.NewRepository()
	jurnalRepo := jurnal.NewRepository()
	logbookRepo := logbook.NewRepository()

	authSvc := auth.NewService(authRepo, pool, cfg, clk, profileResolver)
	userSvc := user.NewService(userRepo, pool)
	akademikSvc := akademik.NewService(akademikRepo, pool)
	tempatSvc := tempat.NewService(tempatRepo, pool)
	periodeSvc := periode.NewService(periodeRepo, pool, clk, actLogger)
	pendaftaranSvc := pendaftaran.NewService(pendaftaranRepo, pool, clk, krsValidator, eligChecker, accessSvc, actLogger)
	dokumenSvc := dokumen.NewService(dokumenRepo, pool, st, accessSvc, cfg)
	kknSvc := kkn.NewService(kknRepo, pool, actLogger)
	jurnalSvc := jurnal.NewService(jurnalRepo, pool, clk, accessSvc, actLogger)
	logbookSvc := logbook.NewService(logbookRepo, pool, clk, accessSvc, actLogger)
	penilaianRepo := penilaian.NewRepository()
	scoreCalc := penilaian.NewScoreCalculator()
	penilaianSvc := penilaian.NewService(pool, penilaianRepo, accessSvc, scoreCalc, actLogger)

	// 6. Inisialisasi Handlers
	authHandler := auth.NewHandler(authSvc)
	userHandler := user.NewHandler(userSvc)
	akademikHandler := akademik.NewHandler(akademikSvc)
	tempatHandler := tempat.NewHandler(tempatSvc)
	periodeHandler := periode.NewHandler(periodeSvc)
	pendaftaranHandler := pendaftaran.NewHandler(pendaftaranSvc)
	dokumenHandler := dokumen.NewHandler(dokumenSvc, cfg)
	kknHandler := kkn.NewHandler(kknSvc)
	kknExtHandler := kkn.NewExtendedHandler(pool, st, int64(cfg.MaxUploadMB)*1024*1024)
	amHandler := am.NewHandler(pool, st, int64(cfg.MaxUploadMB)*1024*1024)
	jurnalHandler := jurnal.NewHandler(jurnalSvc)
	logbookHandler := logbook.NewHandler(logbookSvc)
	penilaianHandler := penilaian.NewHandler(penilaianSvc)
	pengumumanRepo := pengumuman.NewRepository()
	pengumumanSvc := pengumuman.NewService(pengumumanRepo, pool, st, actLogger, cfg)
	pengumumanHandler := pengumuman.NewHandler(pengumumanSvc)
	spdRepo := spd.NewRepository()
	spdSvc := spd.NewService(spdRepo, pool, st, actLogger, cfg)
	spdHandler := spd.NewHandler(spdSvc, cfg)
	dashboardRepo := dashboard.NewRepository()
	dashboardSvc := dashboard.NewService(dashboardRepo, pool)
	dashboardHandler := dashboard.NewHandler(dashboardSvc)
	logaktivitasRepo := logaktivitas.NewRepository()
	logaktivitasSvc := logaktivitas.NewService(logaktivitasRepo, pool)
	logaktivitasHandler := logaktivitas.NewHandler(logaktivitasSvc)
	pengaturanRepo := pengaturan.NewRepository()
	pengaturanSvc := pengaturan.NewService(pengaturanRepo, pool)
	pengaturanHandler := pengaturan.NewHandler(pengaturanSvc)

	// 7. Middleware Keamanan
	authMiddleware := middleware.Auth(cfg.JWTSecret)
	adminRoleMiddleware := middleware.RequireRoles("admin")
	pegawaiOrAdminMiddleware := middleware.RequireRoles("admin", "pegawai")
	loginLimit := 5
	if cfg.AppEnv == "testing" || cfg.AppEnv == "test" || gin.Mode() == gin.TestMode || os.Getenv("TEST_DATABASE_URL") != "" {
		loginLimit = 100
	}
	loginLimiter := middleware.NewLoginRateLimiter(loginLimit, 1*time.Minute)

	// 8. Rute /api/v1
	apiV1 := router.Group("/api/v1")
	{
		// Modul Auth
		authGroup := apiV1.Group("/auth")
		auth.RegisterRoutes(authGroup, authHandler, authMiddleware, loginLimiter.Middleware())

		// Rute Admin /api/v1/admin (RequireRoles("admin"))
		adminGroup := apiV1.Group("/admin", authMiddleware, adminRoleMiddleware)
		{
			user.RegisterAdminRoutes(adminGroup, userHandler)
			akademik.RegisterRoutes(adminGroup, nil, akademikHandler)
			periode.RegisterRoutes(adminGroup, nil, periodeHandler)
			pendaftaran.RegisterRoutes(adminGroup, nil, pendaftaranHandler)
			kkn.RegisterRoutes(adminGroup, nil, kknHandler)
			pengumuman.RegisterRoutes(adminGroup, nil, pengumumanHandler)
		}

		// Rute Pengelola Penilaian, Tempat, Dosen Penguji, KKN Lanjutan, & AM /api/v1/admin (Admin Utama, Operator, & PIC/Pegawai)
		adminOrPegawaiGroup := apiV1.Group("/admin", authMiddleware, pegawaiOrAdminMiddleware)
		{
			user.RegisterMasterReadRoutes(adminOrPegawaiGroup, userHandler)
			tempat.RegisterRoutes(adminOrPegawaiGroup, nil, tempatHandler)
			pendaftaran.RegisterAdminOrPegawaiRoutes(adminOrPegawaiGroup, pendaftaranHandler)
			penilaian.RegisterAdminRoutes(adminOrPegawaiGroup, penilaianHandler)
			kkn.RegisterExtendedRoutes(adminOrPegawaiGroup, nil, kknExtHandler)
			am.RegisterRoutes(adminOrPegawaiGroup, nil, amHandler)
		}

		// Rute Baca Master Mahasiswa & Dosen /api/v1/mahasiswa & /api/v1/dosen (Admin, Operator, & Pegawai/PIC)
		masterReadGroup := apiV1.Group("", authMiddleware, pegawaiOrAdminMiddleware)
		{
			user.RegisterMasterReadRoutes(masterReadGroup, userHandler)
		}

		// Rute Terautentikasi /api/v1/ (Akademik, Tempat, Periode, Pendaftaran, Dokumen, KKN, Jurnal, Logbook, & Penilaian)
		authGroupGeneral := apiV1.Group("", authMiddleware)
		{
			user.RegisterAuthRoutes(authGroupGeneral, userHandler)
			akademik.RegisterRoutes(nil, authGroupGeneral, akademikHandler)
			tempat.RegisterRoutes(nil, authGroupGeneral, tempatHandler)
			periode.RegisterRoutes(nil, authGroupGeneral, periodeHandler)
			pendaftaran.RegisterRoutes(nil, authGroupGeneral, pendaftaranHandler)
			dokumen.RegisterRoutes(authGroupGeneral, dokumenHandler)
			kkn.RegisterRoutes(nil, authGroupGeneral, kknHandler)
			kkn.RegisterExtendedRoutes(nil, authGroupGeneral, kknExtHandler)
			am.RegisterRoutes(nil, authGroupGeneral, amHandler)
			jurnal.RegisterRoutes(authGroupGeneral, jurnalHandler)
			logbook.RegisterRoutes(authGroupGeneral, logbookHandler)
			penilaian.RegisterRoutes(authGroupGeneral, penilaianHandler)
			pengumuman.RegisterRoutes(nil, authGroupGeneral, pengumumanHandler)
			spd.RegisterRoutes(authGroupGeneral, spdHandler, pegawaiOrAdminMiddleware)
			dashboard.RegisterRoutes(authGroupGeneral, dashboardHandler)
			logaktivitas.RegisterRoutes(authGroupGeneral, logaktivitasHandler)
			pengaturan.RegisterRoutes(authGroupGeneral, pengaturanHandler, pegawaiOrAdminMiddleware)
		}
	}

	// 9. Alias Rute Langsung (tanpa /api/v1) untuk fleksibilitas klien
	{
		// /auth
		authDirect := router.Group("/auth")
		auth.RegisterRoutes(authDirect, authHandler, authMiddleware, loginLimiter.Middleware())

		// /admin
		adminDirect := router.Group("/admin", authMiddleware, adminRoleMiddleware)
		{
			user.RegisterAdminRoutes(adminDirect, userHandler)
			akademik.RegisterRoutes(adminDirect, nil, akademikHandler)
			periode.RegisterRoutes(adminDirect, nil, periodeHandler)
			pendaftaran.RegisterRoutes(adminDirect, nil, pendaftaranHandler)
			kkn.RegisterRoutes(adminDirect, nil, kknHandler)
			penilaian.RegisterAdminRoutes(adminDirect, penilaianHandler)
			pengumuman.RegisterRoutes(adminDirect, nil, pengumumanHandler)
		}

		// /admin baca master mahasiswa & dosen, kelola tempat, & dosen penguji (Admin, Operator, & Pegawai/PIC)
		adminOrPegawaiDirect := router.Group("/admin", authMiddleware, pegawaiOrAdminMiddleware)
		{
			user.RegisterMasterReadRoutes(adminOrPegawaiDirect, userHandler)
			tempat.RegisterRoutes(adminOrPegawaiDirect, nil, tempatHandler)
			pendaftaran.RegisterAdminOrPegawaiRoutes(adminOrPegawaiDirect, pendaftaranHandler)
		}

		// /tempat-program, /periode, /pendaftaran, /dokumen, /fakultas, /jurusan, /program-studi, /kkn, /jurnal, /logbook, /penilaian langsung
		masterReadDirect := router.Group("", authMiddleware, pegawaiOrAdminMiddleware)
		{
			user.RegisterMasterReadRoutes(masterReadDirect, userHandler)
		}

		authDirectGeneral := router.Group("", authMiddleware)
		{
			user.RegisterAuthRoutes(authDirectGeneral, userHandler)
			akademik.RegisterRoutes(nil, authDirectGeneral, akademikHandler)
			tempat.RegisterRoutes(nil, authDirectGeneral, tempatHandler)
			periode.RegisterRoutes(nil, authDirectGeneral, periodeHandler)
			pendaftaran.RegisterRoutes(nil, authDirectGeneral, pendaftaranHandler)
			dokumen.RegisterRoutes(authDirectGeneral, dokumenHandler)
			kkn.RegisterRoutes(nil, authDirectGeneral, kknHandler)
			jurnal.RegisterRoutes(authDirectGeneral, jurnalHandler)
			logbook.RegisterRoutes(authDirectGeneral, logbookHandler)
			penilaian.RegisterRoutes(authDirectGeneral, penilaianHandler)
			pengumuman.RegisterRoutes(nil, authDirectGeneral, pengumumanHandler)
			spd.RegisterRoutes(authDirectGeneral, spdHandler, pegawaiOrAdminMiddleware)
			dashboard.RegisterRoutes(authDirectGeneral, dashboardHandler)
			logaktivitas.RegisterRoutes(authDirectGeneral, logaktivitasHandler)
		}
	}

	return router
}

// HealthHandler memeriksa konektivitas database dan mengembalikan status sistem.
func HealthHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()

		if pool == nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status":   "error",
				"database": "down",
			})
			return
		}

		err := pool.Ping(ctx)
		if err != nil {
			slog.ErrorContext(ctx, "health check: database tidak dapat dijangkau", "error", err)
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status":   "error",
				"database": "down",
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status":   "ok",
			"database": "up",
		})
	}
}

// activityLoggerAdapter mengadaptasi auth.Repository untuk implementasi periode.ActivityLogger.
type activityLoggerAdapter struct {
	authRepo auth.Repository
	pool     *pgxpool.Pool
}

func (a *activityLoggerAdapter) Log(ctx context.Context, userID int, action string, status bool, ip, userAgent string) error {
	u, err := a.authRepo.FindUserByID(ctx, a.pool, userID)
	namaUser := "Unknown"
	if err == nil && u != nil {
		namaUser = u.Username
	}

	var ipPtr, uaPtr *string
	if ip != "" {
		ipPtr = &ip
	}
	if userAgent != "" {
		uaPtr = &userAgent
	}

	return a.authRepo.CreateLogAktivitas(ctx, a.pool, &auth.LogAktivitas{
		UserID:       userID,
		NamaUser:     namaUser,
		IPUser:       ipPtr,
		AgentBrowser: uaPtr,
		Action:       action,
		Status:       status,
	})
}
