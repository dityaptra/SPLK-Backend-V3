package dashboard

import "github.com/gin-gonic/gin"

// RegisterRoutes mendaftarkan rute-rute dashboard ke router Gin.
func RegisterRoutes(rg *gin.RouterGroup, h *Handler) {
	rg.GET("/dashboard/stats", h.GetStats)
	rg.GET("/dashboard/magang", h.GetMagangStats)
	rg.GET("/admin/magang/dashboard", h.GetMagangStats)
}
