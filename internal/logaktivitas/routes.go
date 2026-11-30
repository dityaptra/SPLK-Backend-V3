package logaktivitas

import "github.com/gin-gonic/gin"

// RegisterRoutes mendaftarkan rute-rute endpoint log aktivitas ke router Gin.
func RegisterRoutes(rg *gin.RouterGroup, h *Handler) {
	rg.GET("/log-aktivitas", h.List)
	rg.GET("/log-aktivitas/:id", h.GetByID)
}
