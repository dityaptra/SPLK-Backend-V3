package kkn

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"splk-backend/internal/platform/storage"
)

// ExtendedHandler menggabungkan seluruh sub-handler fitur lanjutan KKN.
type ExtendedHandler struct {
	Wilayah     *WilayahHandler
	Blog        *BlogHandler
	Pemonev     *PemonevHandler
	RunningText *RunningTextHandler
	Kuota       *KuotaHandler
}

// NewExtendedHandler membuat instance ExtendedHandler untuk fitur lanjutan KKN.
func NewExtendedHandler(pool *pgxpool.Pool, st storage.Storage, maxUploadBytes int64) *ExtendedHandler {
	return &ExtendedHandler{
		Wilayah:     NewWilayahHandler(pool),
		Blog:        NewBlogHandler(pool, st, maxUploadBytes),
		Pemonev:     NewPemonevHandler(pool),
		RunningText: NewRunningTextHandler(pool),
		Kuota:       NewKuotaHandler(pool),
	}
}

// RegisterExtendedRoutes mendaftarkan rute Master Wilayah, Blog, Pemonev, Running Text, dan Kuota Prodi KKN.
func RegisterExtendedRoutes(adminOrPegawai *gin.RouterGroup, authGroup *gin.RouterGroup, eh *ExtendedHandler) {
	if adminOrPegawai != nil {
		adminKKN := adminOrPegawai.Group("/kkn")
		{
			// Master Wilayah (Admin/Operator/PIC)
			adminKKN.POST("/wilayah/kabupaten", eh.Wilayah.CreateKabupaten)
			adminKKN.PUT("/wilayah/kabupaten/:id", eh.Wilayah.UpdateKabupaten)
			adminKKN.DELETE("/wilayah/kabupaten/:id", eh.Wilayah.DeleteKabupaten)

			adminKKN.POST("/wilayah/kecamatan", eh.Wilayah.CreateKecamatan)
			adminKKN.PUT("/wilayah/kecamatan/:id", eh.Wilayah.UpdateKecamatan)
			adminKKN.DELETE("/wilayah/kecamatan/:id", eh.Wilayah.DeleteKecamatan)

			adminKKN.POST("/wilayah/desa", eh.Wilayah.CreateDesa)
			adminKKN.PUT("/wilayah/desa/:id", eh.Wilayah.UpdateDesa)
			adminKKN.DELETE("/wilayah/desa/:id", eh.Wilayah.DeleteDesa)

			// Pemonev KKN
			adminKKN.POST("/pemonev", eh.Pemonev.AssignPemonev)
			adminKKN.DELETE("/pemonev/:id", eh.Pemonev.DeletePemonev)

			// Running Text KKN
			adminKKN.POST("/running-text", eh.RunningText.CreateRunningText)
			adminKKN.PUT("/running-text/:id", eh.RunningText.UpdateRunningText)
			adminKKN.DELETE("/running-text/:id", eh.RunningText.DeleteRunningText)

			// Kuota Prodi KKN
			adminKKN.POST("/kuota-prodi", eh.Kuota.UpsertKuota)
			adminKKN.DELETE("/kuota-prodi/:id", eh.Kuota.DeleteKuota)
		}
	}

	if authGroup != nil {
		kknPublic := authGroup.Group("/kkn")
		{
			// Wilayah (Read)
			kknPublic.GET("/wilayah/kabupaten", eh.Wilayah.ListKabupaten)
			kknPublic.GET("/wilayah/kecamatan", eh.Wilayah.ListKecamatan)
			kknPublic.GET("/wilayah/desa", eh.Wilayah.ListDesa)

			// Blog KKN (Mahasiswa, Dosen, Admin)
			kknPublic.GET("/blog", eh.Blog.ListBlog)
			kknPublic.GET("/blog/:id", eh.Blog.GetBlog)
			kknPublic.GET("/blog/:id/foto", eh.Blog.DownloadFotoBlog)
			kknPublic.POST("/blog", eh.Blog.CreateBlog)
			kknPublic.PUT("/blog/:id", eh.Blog.UpdateBlog)
			kknPublic.DELETE("/blog/:id", eh.Blog.DeleteBlog)

			// Pemonev, Running Text, Kuota Prodi (Read)
			kknPublic.GET("/pemonev", eh.Pemonev.ListPemonev)
			kknPublic.GET("/running-text", eh.RunningText.ListRunningText)
			kknPublic.GET("/kuota-prodi", eh.Kuota.ListKuota)
		}
	}
}
