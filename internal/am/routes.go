package am

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"splk-backend/internal/platform/storage"
)

// Handler menggabungkan seluruh sub-handler fitur Asistensi Mengajar (AM).
type Handler struct {
	Konfigurasi      *KonfigurasiHandler
	KuotaMonev       *KuotaMonevHandler
	ViconKolaborasi  *ViconKolaborasiHandler
	DokumenInstrumen *DokumenInstrumenHandler
	Piagam           *PiagamHandler
}

// NewHandler membuat instance Handler untuk seluruh fitur AM.
func NewHandler(pool *pgxpool.Pool, st storage.Storage, maxUploadBytes int64) *Handler {
	return &Handler{
		Konfigurasi:      NewKonfigurasiHandler(pool),
		KuotaMonev:       NewKuotaMonevHandler(pool),
		ViconKolaborasi:  NewViconKolaborasiHandler(pool, st, maxUploadBytes),
		DokumenInstrumen: NewDokumenInstrumenHandler(pool, st, maxUploadBytes),
		Piagam:           NewPiagamHandler(pool, st, maxUploadBytes),
	}
}

// RegisterRoutes mendaftarkan seluruh rute AM pada router admin/pegawai dan router umum terautentikasi.
func RegisterRoutes(adminOrPegawai *gin.RouterGroup, authGroup *gin.RouterGroup, h *Handler) {
	if adminOrPegawai != nil {
		adminAM := adminOrPegawai.Group("/am")
		{
			// 1. Flag Jenis AM
			adminAM.POST("/flag-jenis", h.Konfigurasi.CreateFlagJenis)
			adminAM.PUT("/flag-jenis/:id", h.Konfigurasi.UpdateFlagJenis)
			adminAM.DELETE("/flag-jenis/:id", h.Konfigurasi.DeleteFlagJenis)

			// 2 & 3. Pengaturan Jurnal & Proker AM
			adminAM.PUT("/pengaturan", h.Konfigurasi.UpsertPengaturan)

			// 6. Jenis Berkas AM
			adminAM.POST("/jenis-berkas", h.Konfigurasi.CreateJenisBerkas)
			adminAM.PUT("/jenis-berkas/:id", h.Konfigurasi.UpdateJenisBerkas)
			adminAM.DELETE("/jenis-berkas/:id", h.Konfigurasi.DeleteJenisBerkas)

			// 4. Prasyarat Berkas AM
			adminAM.POST("/prasyarat-berkas", h.Konfigurasi.UpsertPrasyaratBerkas)
			adminAM.DELETE("/prasyarat-berkas/:id", h.Konfigurasi.DeletePrasyaratBerkas)

			// 7. Kuota Prodi AM
			adminAM.POST("/kuota-prodi", h.KuotaMonev.UpsertKuota)
			adminAM.DELETE("/kuota-prodi/:id", h.KuotaMonev.DeleteKuota)

			// 9. Vicon AM
			adminAM.POST("/vicon", h.ViconKolaborasi.CreateVicon)
			adminAM.PUT("/vicon/:id", h.ViconKolaborasi.UpdateVicon)
			adminAM.DELETE("/vicon/:id", h.ViconKolaborasi.DeleteVicon)

			// 11. Dokumen Instrumen AM
			adminAM.POST("/dokumen-instrumen", h.DokumenInstrumen.CreateDokumenInstrumen)
			adminAM.DELETE("/dokumen-instrumen/:id", h.DokumenInstrumen.DeleteDokumenInstrumen)

			// 12. Piagam Guru Pamong AM
			adminAM.POST("/piagam", h.Piagam.CreatePiagam)
			adminAM.PUT("/piagam/:id", h.Piagam.UpdatePiagam)
			adminAM.DELETE("/piagam/:id", h.Piagam.DeletePiagam)
		}
	}

	if authGroup != nil {
		amPublic := authGroup.Group("/am")
		{
			// Konfigurasi (Read)
			amPublic.GET("/flag-jenis", h.Konfigurasi.ListFlagJenis)
			amPublic.GET("/pengaturan", h.Konfigurasi.GetPengaturan)
			amPublic.GET("/jenis-berkas", h.Konfigurasi.ListJenisBerkas)
			amPublic.GET("/prasyarat-berkas", h.Konfigurasi.ListPrasyaratBerkas)

			// Kuota Prodi AM (Read)
			amPublic.GET("/kuota-prodi", h.KuotaMonev.ListKuota)

			// 8. Monev AM (Read + Write untuk Admin/PIC/Dosen)
			amPublic.GET("/monev", h.KuotaMonev.ListMonev)
			amPublic.POST("/monev", h.KuotaMonev.CreateMonev)
			amPublic.PUT("/monev/:id", h.KuotaMonev.UpdateMonev)
			amPublic.DELETE("/monev/:id", h.KuotaMonev.DeleteMonev)

			// 9. Vicon AM (Read)
			amPublic.GET("/vicon", h.ViconKolaborasi.ListVicon)

			// 10. Ruang Kolaboratif AM (Percakapan, Pesan, & Lampiran)
			amPublic.GET("/ruang-kolaboratif", h.ViconKolaborasi.ListRuang)
			amPublic.POST("/ruang-kolaboratif", h.ViconKolaborasi.CreateRuang)
			amPublic.GET("/ruang-kolaboratif/:id/pesan", h.ViconKolaborasi.ListPesan)
			amPublic.POST("/ruang-kolaboratif/:id/pesan", h.ViconKolaborasi.CreatePesan)
			amPublic.GET("/pesan-kolaboratif/:msgId/lampiran", h.ViconKolaborasi.DownloadLampiranPesan)

			// 11. Dokumen Instrumen AM (List & Download)
			amPublic.GET("/dokumen-instrumen", h.DokumenInstrumen.ListDokumenInstrumen)
			amPublic.GET("/dokumen-instrumen/:id/download", h.DokumenInstrumen.DownloadDokumenInstrumen)

			// 12. Piagam Guru Pamong AM (List, Summary, & Download)
			amPublic.GET("/piagam", h.Piagam.ListPiagam)
			amPublic.GET("/piagam/:id/download", h.Piagam.DownloadPiagam)
		}
	}
}
