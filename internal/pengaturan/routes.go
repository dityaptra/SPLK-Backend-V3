package pengaturan

import "github.com/gin-gonic/gin"

// RegisterRoutes mendaftarkan endpoint pengaturan sistem pada router terautentikasi.
func RegisterRoutes(rg *gin.RouterGroup, h *Handler, adminOrPegawai gin.HandlerFunc) {
	g := rg.Group("/pengaturan", adminOrPegawai)
	{
		g.GET("", h.Get)
		g.PUT("", h.Update)
		g.GET("/magang", h.GetMagang)
		g.PUT("/magang", h.UpdateMagang)
	}
}
