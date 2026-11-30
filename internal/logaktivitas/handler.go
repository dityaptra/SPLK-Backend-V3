package logaktivitas

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"splk-backend/internal/middleware"
	"splk-backend/internal/platform/httpx"
)

// Handler menangani request HTTP untuk modul log aktivitas.
type Handler struct {
	svc Service
}

// NewHandler membuat instance Handler baru untuk log aktivitas.
func NewHandler(svc Service) *Handler {
	return &Handler{svc: svc}
}

// List godoc
// @Summary Ambil daftar log aktivitas sistem
// @Description Mengambil riwayat audit log aktivitas dengan filter dan paginasi. Admin dan Pegawai dapat melihat seluruh log sistem; pengguna lain hanya melihat log miliknya sendiri.
// @Tags Log Aktivitas
// @Security BearerAuth
// @Produce json
// @Param id_user query int false "Filter berdasarkan ID User (khusus Admin/Pegawai)"
// @Param action query string false "Filter berdasarkan jenis aksi (contoh: login, logout, aktifkan_periode)"
// @Param status query bool false "Filter berdasarkan status keberhasilan (true = berhasil, false = gagal)"
// @Param search query string false "Pencarian nama user, action, atau IP address"
// @Param start_date query string false "Tanggal awal (format: YYYY-MM-DD)"
// @Param end_date query string false "Tanggal akhir (format: YYYY-MM-DD)"
// @Param page query int false "Nomor halaman (default: 1)"
// @Param limit query int false "Jumlah data per halaman (default: 20, max: 100)"
// @Success 200 {object} httpx.ListResponse{data=[]LogAktivitasResponse}
// @Failure 401 {object} httpx.AppError
// @Failure 500 {object} httpx.AppError
// @Router /log-aktivitas [get]
func (h *Handler) List(c *gin.Context) {
	actor, ok := middleware.ActorFrom(c)
	if !ok {
		httpx.WriteError(c, httpx.Unauthorized("UNAUTHORIZED", "autentikasi diperlukan"))
		return
	}

	p := httpx.ParsePagination(c)

	filter := LogAktivitasFilter{
		Action:    strings.TrimSpace(c.Query("action")),
		Search:    strings.TrimSpace(c.Query("search")),
		StartDate: strings.TrimSpace(c.Query("start_date")),
		EndDate:   strings.TrimSpace(c.Query("end_date")),
	}

	if idUserStr := c.Query("id_user"); idUserStr != "" {
		if idUser, err := strconv.Atoi(idUserStr); err == nil && idUser > 0 {
			filter.IDUser = &idUser
		}
	}

	if statusStr := c.Query("status"); statusStr != "" {
		if st, err := strconv.ParseBool(statusStr); err == nil {
			filter.Status = &st
		}
	}

	items, meta, err := h.svc.ListLogs(c.Request.Context(), actor, filter, p)
	if err != nil {
		httpx.WriteError(c, err)
		return
	}

	httpx.List(c, items, meta)
}

// GetByID godoc
// @Summary Ambil detail log aktivitas berdasarkan ID
// @Description Mengambil satu entri audit log aktivitas spesifik. Pengguna biasa hanya dapat mengakses log miliknya.
// @Tags Log Aktivitas
// @Security BearerAuth
// @Produce json
// @Param id path int true "ID Log Aktivitas"
// @Success 200 {object} httpx.SingleResponse{data=LogAktivitasResponse}
// @Failure 400 {object} httpx.AppError
// @Failure 401 {object} httpx.AppError
// @Failure 403 {object} httpx.AppError
// @Failure 404 {object} httpx.AppError
// @Router /log-aktivitas/{id} [get]
func (h *Handler) GetByID(c *gin.Context) {
	actor, ok := middleware.ActorFrom(c)
	if !ok {
		httpx.WriteError(c, httpx.Unauthorized("UNAUTHORIZED", "autentikasi diperlukan"))
		return
	}

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		httpx.WriteError(c, httpx.BadRequest("ID_TIDAK_VALID", "parameter id harus berupa angka positif"))
		return
	}

	item, err := h.svc.GetLogByID(c.Request.Context(), actor, id)
	if err != nil {
		httpx.WriteError(c, err)
		return
	}

	httpx.OK(c, item)
}
