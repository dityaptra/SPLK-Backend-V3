// Package pengumuman menyediakan registrasi rute Gin untuk modul pengumuman.
package pengumuman

import "github.com/gin-gonic/gin"

// RegisterRoutes mendaftarkan seluruh endpoint pengumuman ke router Gin.
// adminGroup: grup router yang diproteksi oleh RequireRoles("admin").
// authGroup: grup router untuk pengguna yang terautentikasi (login).
func RegisterRoutes(adminGroup *gin.RouterGroup, authGroup *gin.RouterGroup, h *Handler) {
	// Endpoint tulis dan manajemen oleh admin
	if adminGroup != nil {
		adminGroup.POST("/pengumuman", h.Create)
		adminGroup.PUT("/pengumuman/:id", h.Update)
		adminGroup.DELETE("/pengumuman/:id", h.Delete)
		adminGroup.GET("/pengumuman", h.ListAdmin)
		adminGroup.GET("/pengumuman/:id", h.GetByID)
		adminGroup.POST("/pengumuman/:id/lampiran", h.UploadLampiran)
		adminGroup.DELETE("/pengumuman/:id/lampiran", h.DeleteLampiran)
	}

	// Endpoint baca dan akses untuk seluruh pengguna terautentikasi
	if authGroup != nil {
		authGroup.GET("/pengumuman", h.ListUser)
		authGroup.GET("/pengumuman/:id", h.GetByID)
		authGroup.GET("/pengumuman/:id/lampiran", h.DownloadLampiran)
		// Mengizinkan operator/pegawai mengakses aksi pengumuman langsung
		authGroup.POST("/pengumuman", h.Create)
		authGroup.PUT("/pengumuman/:id", h.Update)
		authGroup.DELETE("/pengumuman/:id", h.Delete)
		authGroup.POST("/pengumuman/:id/lampiran", h.UploadLampiran)
		authGroup.DELETE("/pengumuman/:id/lampiran", h.DeleteLampiran)
	}
}
