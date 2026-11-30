package dashboard

import (
	"github.com/gin-gonic/gin"

	"splk-backend/internal/middleware"
	"splk-backend/internal/platform/httpx"
)

// Handler menangani request HTTP untuk modul dashboard.
type Handler struct {
	svc Service
}

// NewHandler membuat instance Handler baru untuk dashboard.
func NewHandler(svc Service) *Handler {
	return &Handler{svc: svc}
}

// GetStats godoc
// @Summary Ambil data statistik agregat dashboard
// @Description Mengembalikan ringkasan statistik sistem beserta metrik personal sesuai aktor yang sedang login.
// @Tags Dashboard
// @Security BearerAuth
// @Produce json
// @Success 200 {object} DashboardStatsResponse
// @Failure 401 {object} httpx.AppError
// @Router /dashboard/stats [get]
func (h *Handler) GetStats(c *gin.Context) {
	actor, ok := middleware.ActorFrom(c)
	if !ok {
		httpx.WriteError(c, httpx.Unauthorized("UNAUTHORIZED", "autentikasi diperlukan"))
		return
	}

	res, err := h.svc.GetDashboardStats(c.Request.Context(), actor)
	if err != nil {
		httpx.WriteError(c, err)
		return
	}

	httpx.OK(c, res)
}
