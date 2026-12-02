package pengaturan

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"splk-backend/internal/middleware"
	"splk-backend/internal/platform/httpx"
)

// Handler menangani endpoint HTTP untuk pengaturan sistem.
type Handler struct {
	svc Service
}

// NewHandler membuat instance Handler pengaturan sistem baru.
func NewHandler(svc Service) *Handler {
	return &Handler{svc: svc}
}

// Get godoc
// @Summary Ambil pengaturan sistem
// @Description Mengambil konfigurasi email notifikasi, template pesan, dan batas input jurnal (default program=magang).
// @Tags Pengaturan
// @Produce json
// @Security BearerAuth
// @Param program query string false "Jenis program (magang, kkn, asistensi_mengajar)"
// @Success 200 {object} httpx.SingleResponse{data=PengaturanResponse}
// @Failure 401 {object} httpx.AppError
// @Failure 403 {object} httpx.AppError
// @Router /pengaturan [get]
func (h *Handler) Get(c *gin.Context) {
	actor, ok := middleware.ActorFrom(c)
	if !ok {
		c.Error(httpx.Unauthorized("UNAUTHORIZED", "autentikasi diperlukan"))
		return
	}

	program := c.DefaultQuery("program", "magang")
	res, err := h.svc.GetPengaturan(c.Request.Context(), actor, program)
	if err != nil {
		c.Error(err)
		return
	}

	httpx.OK(c, res)
}

// GetMagang godoc
// @Summary Ambil pengaturan sistem Magang
// @Description Mengambil konfigurasi sistem khusus program Magang.
// @Tags Pengaturan
// @Produce json
// @Security BearerAuth
// @Success 200 {object} httpx.SingleResponse{data=PengaturanResponse}
// @Failure 401 {object} httpx.AppError
// @Failure 403 {object} httpx.AppError
// @Router /pengaturan/magang [get]
func (h *Handler) GetMagang(c *gin.Context) {
	actor, ok := middleware.ActorFrom(c)
	if !ok {
		c.Error(httpx.Unauthorized("UNAUTHORIZED", "autentikasi diperlukan"))
		return
	}

	res, err := h.svc.GetPengaturan(c.Request.Context(), actor, "magang")
	if err != nil {
		c.Error(err)
		return
	}

	httpx.OK(c, res)
}

// Update godoc
// @Summary Perbarui pengaturan sistem
// @Description Memperbarui username email SMTP, password email (opsional jika tidak diubah), template pesan email, dan batas input jurnal.
// @Tags Pengaturan
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param program query string false "Jenis program (default: magang)"
// @Param request body UpdatePengaturanRequest true "Payload pengaturan sistem"
// @Success 200 {object} httpx.SingleResponse{data=PengaturanResponse}
// @Failure 400 {object} httpx.AppError
// @Failure 403 {object} httpx.AppError
// @Failure 422 {object} httpx.AppError
// @Router /pengaturan [put]
func (h *Handler) Update(c *gin.Context) {
	actor, ok := middleware.ActorFrom(c)
	if !ok {
		c.Error(httpx.Unauthorized("UNAUTHORIZED", "autentikasi diperlukan"))
		return
	}

	var req UpdatePengaturanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(httpx.BadRequest("VALIDASI_GAGAL", err.Error()))
		return
	}

	program := c.DefaultQuery("program", "magang")
	res, err := h.svc.UpdatePengaturan(c.Request.Context(), actor, program, req)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    http.StatusOK,
		"status":  "success",
		"message": "Perubahan pengaturan berhasil disimpan",
		"data":    res,
	})
}

// UpdateMagang godoc
// @Summary Perbarui pengaturan sistem Magang
// @Description Memperbarui pengaturan sistem khusus program Magang.
// @Tags Pengaturan
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body UpdatePengaturanRequest true "Payload pengaturan sistem Magang"
// @Success 200 {object} httpx.SingleResponse{data=PengaturanResponse}
// @Failure 400 {object} httpx.AppError
// @Failure 403 {object} httpx.AppError
// @Failure 422 {object} httpx.AppError
// @Router /pengaturan/magang [put]
func (h *Handler) UpdateMagang(c *gin.Context) {
	actor, ok := middleware.ActorFrom(c)
	if !ok {
		c.Error(httpx.Unauthorized("UNAUTHORIZED", "autentikasi diperlukan"))
		return
	}

	var req UpdatePengaturanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(httpx.BadRequest("VALIDASI_GAGAL", err.Error()))
		return
	}
	req.JenisProgram = "magang"

	res, err := h.svc.UpdatePengaturan(c.Request.Context(), actor, "magang", req)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    http.StatusOK,
		"status":  "success",
		"message": "Perubahan pengaturan magang berhasil disimpan",
		"data":    res,
	})
}
