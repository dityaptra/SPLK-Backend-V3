package dashboard

import (
	"strings"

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
// @Description Mengembalikan ringkasan statistik sistem beserta metrik personal sesuai aktor yang sedang login. Jika menyertakan query parameter ?program=magang, akan mengembalikan format khusus card dashboard admin magang.
// @Tags Dashboard
// @Security BearerAuth
// @Produce json
// @Param program query string false "Filter jenis program (misal: magang)"
// @Success 200 {object} DashboardStatsResponse
// @Failure 401 {object} httpx.AppError
// @Router /dashboard/stats [get]
func (h *Handler) GetStats(c *gin.Context) {
	actor, ok := middleware.ActorFrom(c)
	if !ok {
		httpx.WriteError(c, httpx.Unauthorized("UNAUTHORIZED", "autentikasi diperlukan"))
		return
	}

	program := strings.ToLower(strings.TrimSpace(c.Query("program")))
	if program == "" {
		program = strings.ToLower(strings.TrimSpace(c.Query("jenis_program")))
	}

	if program == "magang" {
		res, err := h.svc.GetDashboardMagang(c.Request.Context(), actor)
		if err != nil {
			httpx.WriteError(c, err)
			return
		}
		httpx.OK(c, res)
		return
	}

	res, err := h.svc.GetDashboardStats(c.Request.Context(), actor)
	if err != nil {
		httpx.WriteError(c, err)
		return
	}

	httpx.OK(c, res)
}

// GetMagangStats godoc
// @Summary Ambil statistik khusus Dashboard Admin/Operator Magang
// @Description Mengembalikan 8 metrik card utama dashboard magang (Total Mahasiswa, Tempat Magang, Total Mentor, Penilaian Selesai, Belum punya tempat magang, Belum punya mentor, Sedang melaksanakan magang, Progres penilaian) dan daftar aktivitas terbaru.
// @Tags Dashboard
// @Security BearerAuth
// @Produce json
// @Success 200 {object} httpx.SingleResponse{data=DashboardAdminMagangResponse}
// @Failure 401 {object} httpx.AppError
// @Failure 500 {object} httpx.AppError
// @Router /dashboard/magang [get]
func (h *Handler) GetMagangStats(c *gin.Context) {
	actor, ok := middleware.ActorFrom(c)
	if !ok {
		httpx.WriteError(c, httpx.Unauthorized("UNAUTHORIZED", "autentikasi diperlukan"))
		return
	}

	res, err := h.svc.GetDashboardMagang(c.Request.Context(), actor)
	if err != nil {
		httpx.WriteError(c, err)
		return
	}

	httpx.OK(c, res)
}
