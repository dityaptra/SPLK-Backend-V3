package pengumuman

import (
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"splk-backend/internal/middleware"
	"splk-backend/internal/platform/httpx"
)

// Handler menangani request HTTP untuk modul pengumuman.
type Handler struct {
	svc Service
}

// NewHandler membuat instance Handler baru untuk pengumuman.
func NewHandler(svc Service) *Handler {
	return &Handler{svc: svc}
}

// Create godoc
// @Summary Buat pengumuman baru (Admin/Operator)
// @Description Admin atau operator membuat pengumuman baru (judul, isi, status draft/publish, dan berkas lampiran opsional). Mendukung format JSON dan multipart/form-data.
// @Tags Pengumuman
// @Security BearerAuth
// @Accept multipart/form-data,json
// @Produce json
// @Param judul formData string false "Judul pengumuman (multipart)"
// @Param isi formData string false "Isi rincian pengumuman (multipart)"
// @Param status formData string false "Status: draft atau publish (multipart, default: draft)"
// @Param target_role formData string false "Target peran (multipart, opsional)"
// @Param lampiran formData file false "Berkas lampiran (JPG, PNG, PDF, DOC, DOCX maks 5MB)"
// @Param request body CreatePengumumanRequest false "Data pengumuman (JSON)"
// @Success 201 {object} httpx.SingleResponse{data=PengumumanResponse}
// @Failure 400 {object} httpx.AppError
// @Failure 401 {object} httpx.AppError
// @Failure 403 {object} httpx.AppError
// @Failure 422 {object} httpx.AppError
// @Router /admin/pengumuman [post]
func (h *Handler) Create(c *gin.Context) {
	actor, ok := middleware.ActorFrom(c)
	if !ok {
		httpx.WriteError(c, httpx.Unauthorized("UNAUTHORIZED", "autentikasi diperlukan"))
		return
	}

	contentType := c.ContentType()
	var req CreatePengumumanRequest

	if strings.Contains(contentType, "multipart/form-data") {
		req.Judul = c.PostForm("judul")
		req.Isi = c.PostForm("isi")
		req.Status = c.PostForm("status")
		tr := c.PostForm("target_role")
		if tr != "" {
			req.TargetRole = &tr
		}
	} else {
		if err := httpx.BindJSON(c, &req); err != nil {
			httpx.WriteError(c, err)
			return
		}
	}

	res, err := h.svc.CreatePengumuman(c.Request.Context(), actor, req, c.ClientIP(), c.Request.UserAgent())
	if err != nil {
		httpx.WriteError(c, err)
		return
	}

	// Jika multipart form menyertakan file lampiran, langsung proses unggah
	if strings.Contains(contentType, "multipart/form-data") {
		file, header, err := c.Request.FormFile("lampiran")
		if err != nil {
			file, header, err = c.Request.FormFile("file")
		}
		if err == nil && file != nil {
			defer file.Close()
			if seeker, ok := file.(io.ReadSeeker); ok {
				uploaded, err := h.svc.UploadLampiran(c.Request.Context(), actor, res.ID, header.Filename, header.Size, seeker, c.ClientIP(), c.Request.UserAgent())
				if err != nil {
					httpx.WriteError(c, err)
					return
				}
				res = uploaded
			}
		}
	}

	httpx.Created(c, res)
}

// Update godoc
// @Summary Perbarui pengumuman (Admin/Operator)
// @Description Admin atau operator memperbarui judul, isi, status (draft/publish), lampiran, atau target peran pengumuman.
// @Tags Pengumuman
// @Security BearerAuth
// @Accept multipart/form-data,json
// @Produce json
// @Param id path int true "ID Pengumuman"
// @Param judul formData string false "Judul pengumuman (multipart)"
// @Param isi formData string false "Isi rincian pengumuman (multipart)"
// @Param status formData string false "Status: draft atau publish (multipart)"
// @Param target_role formData string false "Target peran (multipart, opsional)"
// @Param lampiran formData file false "Berkas lampiran baru (JPG, PNG, PDF, DOC, DOCX maks 5MB)"
// @Param request body UpdatePengumumanRequest false "Data perubahan pengumuman (JSON)"
// @Success 200 {object} httpx.SingleResponse{data=PengumumanResponse}
// @Failure 400 {object} httpx.AppError
// @Failure 401 {object} httpx.AppError
// @Failure 403 {object} httpx.AppError
// @Failure 404 {object} httpx.AppError
// @Failure 422 {object} httpx.AppError
// @Router /admin/pengumuman/{id} [put]
func (h *Handler) Update(c *gin.Context) {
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

	contentType := c.ContentType()
	var req UpdatePengumumanRequest

	if strings.Contains(contentType, "multipart/form-data") {
		req.Judul = c.PostForm("judul")
		req.Isi = c.PostForm("isi")
		req.Status = c.PostForm("status")
		tr := c.PostForm("target_role")
		if tr != "" {
			req.TargetRole = &tr
		}
	} else {
		if err := httpx.BindJSON(c, &req); err != nil {
			httpx.WriteError(c, err)
			return
		}
	}

	res, err := h.svc.UpdatePengumuman(c.Request.Context(), actor, id, req, c.ClientIP(), c.Request.UserAgent())
	if err != nil {
		httpx.WriteError(c, err)
		return
	}

	// Jika multipart form menyertakan file lampiran baru, langsung simpan
	if strings.Contains(contentType, "multipart/form-data") {
		file, header, err := c.Request.FormFile("lampiran")
		if err != nil {
			file, header, err = c.Request.FormFile("file")
		}
		if err == nil && file != nil {
			defer file.Close()
			if seeker, ok := file.(io.ReadSeeker); ok {
				uploaded, err := h.svc.UploadLampiran(c.Request.Context(), actor, id, header.Filename, header.Size, seeker, c.ClientIP(), c.Request.UserAgent())
				if err != nil {
					httpx.WriteError(c, err)
					return
				}
				res = uploaded
			}
		}
	}

	httpx.OK(c, res)
}

// UploadLampiran godoc
// @Summary Unggah berkas lampiran pengumuman (Admin/Operator)
// @Description Mengunggah berkas gambar atau dokumen pendukung pengumuman (JPG, PNG, PDF, DOC, DOCX maks 5MB).
// @Tags Pengumuman
// @Security BearerAuth
// @Accept multipart/form-data
// @Produce json
// @Param id path int true "ID Pengumuman"
// @Param lampiran formData file true "Berkas lampiran (atau parameter file)"
// @Success 200 {object} httpx.SingleResponse{data=PengumumanResponse}
// @Failure 400 {object} httpx.AppError
// @Failure 401 {object} httpx.AppError
// @Failure 403 {object} httpx.AppError
// @Failure 404 {object} httpx.AppError
// @Failure 422 {object} httpx.AppError
// @Router /admin/pengumuman/{id}/lampiran [post]
func (h *Handler) UploadLampiran(c *gin.Context) {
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

	file, header, err := c.Request.FormFile("lampiran")
	if err != nil {
		file, header, err = c.Request.FormFile("file")
		if err != nil {
			httpx.WriteError(c, httpx.BadRequest("FILE_DIBUTUHKAN", "berkas lampiran wajib diunggah"))
			return
		}
	}
	defer file.Close()

	seeker, ok := file.(io.ReadSeeker)
	if !ok {
		httpx.WriteError(c, httpx.BadRequest("BACA_FILE_GAGAL", "tipe stream file tidak didukung"))
		return
	}

	res, err := h.svc.UploadLampiran(c.Request.Context(), actor, id, header.Filename, header.Size, seeker, c.ClientIP(), c.Request.UserAgent())
	if err != nil {
		httpx.WriteError(c, err)
		return
	}

	httpx.OK(c, res)
}

// DownloadLampiran godoc
// @Summary Unduh atau lihat berkas lampiran pengumuman
// @Description Mengunduh berkas fisik lampiran pengumuman berdasarkan ID pengumuman.
// @Tags Pengumuman
// @Security BearerAuth
// @Produce application/octet-stream
// @Param id path int true "ID Pengumuman"
// @Success 200 {file} binary
// @Failure 401 {object} httpx.AppError
// @Failure 404 {object} httpx.AppError
// @Router /pengumuman/{id}/lampiran [get]
func (h *Handler) DownloadLampiran(c *gin.Context) {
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

	rc, detail, err := h.svc.DownloadLampiran(c.Request.Context(), actor, id)
	if err != nil {
		httpx.WriteError(c, err)
		return
	}
	defer rc.Close()

	filename := "lampiran"
	if detail.LampiranNama != nil && *detail.LampiranNama != "" {
		filename = *detail.LampiranNama
	} else if detail.LampiranURL != nil {
		filename = filepath.Base(*detail.LampiranURL)
	}

	c.Header("Content-Disposition", fmt.Sprintf("inline; filename=%q", filename))
	c.Header("Content-Type", "application/octet-stream")
	c.Status(http.StatusOK)
	_, _ = io.Copy(c.Writer, rc)
}

// DeleteLampiran godoc
// @Summary Hapus berkas lampiran pengumuman (Admin/Operator)
// @Description Menghapus berkas lampiran pengumuman tanpa menghapus pengumuman itu sendiri.
// @Tags Pengumuman
// @Security BearerAuth
// @Produce json
// @Param id path int true "ID Pengumuman"
// @Success 200 {object} httpx.SingleResponse{data=PengumumanResponse}
// @Failure 400 {object} httpx.AppError
// @Failure 401 {object} httpx.AppError
// @Failure 403 {object} httpx.AppError
// @Failure 404 {object} httpx.AppError
// @Router /admin/pengumuman/{id}/lampiran [delete]
func (h *Handler) DeleteLampiran(c *gin.Context) {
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

	res, err := h.svc.DeleteLampiran(c.Request.Context(), actor, id, c.ClientIP(), c.Request.UserAgent())
	if err != nil {
		httpx.WriteError(c, err)
		return
	}

	httpx.OK(c, res)
}

// Delete godoc
// @Summary Hapus pengumuman (Admin/Operator)
// @Description Admin atau operator menghapus pengumuman beserta file lampirannya berdasarkan ID.
// @Tags Pengumuman
// @Security BearerAuth
// @Produce json
// @Param id path int true "ID Pengumuman"
// @Success 200 {object} httpx.SingleResponse{data=map[string]string}
// @Failure 400 {object} httpx.AppError
// @Failure 401 {object} httpx.AppError
// @Failure 403 {object} httpx.AppError
// @Failure 404 {object} httpx.AppError
// @Router /admin/pengumuman/{id} [delete]
func (h *Handler) Delete(c *gin.Context) {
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

	if err := h.svc.DeletePengumuman(c.Request.Context(), actor, id, c.ClientIP(), c.Request.UserAgent()); err != nil {
		httpx.WriteError(c, err)
		return
	}

	httpx.OK(c, gin.H{"message": "pengumuman berhasil dihapus"})
}

// GetByID godoc
// @Summary Ambil detail pengumuman
// @Description Mengambil detail satu pengumuman. Pengguna biasa hanya dapat mengakses pengumuman berstatus publish yang target_role-nya sesuai.
// @Tags Pengumuman
// @Security BearerAuth
// @Produce json
// @Param id path int true "ID Pengumuman"
// @Success 200 {object} httpx.SingleResponse{data=PengumumanResponse}
// @Failure 400 {object} httpx.AppError
// @Failure 401 {object} httpx.AppError
// @Failure 404 {object} httpx.AppError
// @Router /pengumuman/{id} [get]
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

	res, err := h.svc.GetPengumumanByID(c.Request.Context(), actor, id)
	if err != nil {
		httpx.WriteError(c, err)
		return
	}

	httpx.OK(c, res)
}

// ListAdmin godoc
// @Summary Daftar seluruh pengumuman (Admin/Operator)
// @Description Admin dan operator melihat seluruh daftar pengumuman sistem dengan filter target role, status (draft/publish), dan pencarian teks.
// @Tags Pengumuman
// @Security BearerAuth
// @Produce json
// @Param target_role query string false "Filter target role"
// @Param status query string false "Filter status (draft / publish)"
// @Param search query string false "Pencarian judul atau isi"
// @Param page query int false "Nomor halaman (default: 1)"
// @Param limit query int false "Jumlah data per halaman (default: 20)"
// @Success 200 {object} httpx.ListResponse{data=[]PengumumanResponse}
// @Failure 401 {object} httpx.AppError
// @Failure 403 {object} httpx.AppError
// @Router /admin/pengumuman [get]
func (h *Handler) ListAdmin(c *gin.Context) {
	actor, ok := middleware.ActorFrom(c)
	if !ok {
		httpx.WriteError(c, httpx.Unauthorized("UNAUTHORIZED", "autentikasi diperlukan"))
		return
	}

	p := httpx.ParsePagination(c)
	filter := PengumumanFilter{
		TargetRole: c.Query("target_role"),
		Status:     NormalizeStatus(c.Query("status")),
		Search:     c.Query("search"),
	}
	if c.Query("status") == "" {
		filter.Status = ""
	}

	items, meta, err := h.svc.ListPengumumanAdmin(c.Request.Context(), actor, filter, p)
	if err != nil {
		httpx.WriteError(c, err)
		return
	}

	httpx.List(c, items, meta)
}

// ListUser godoc
// @Summary Daftar pengumuman terpublikasi (Pengguna Login)
// @Description Pengguna melihat daftar pengumuman berstatus publish yang relevan dengan perannya (termasuk pengumuman umum/publik).
// @Tags Pengumuman
// @Security BearerAuth
// @Produce json
// @Param search query string false "Pencarian judul atau isi"
// @Param page query int false "Nomor halaman (default: 1)"
// @Param limit query int false "Jumlah data per halaman (default: 20)"
// @Success 200 {object} httpx.ListResponse{data=[]PengumumanResponse}
// @Failure 401 {object} httpx.AppError
// @Router /pengumuman [get]
func (h *Handler) ListUser(c *gin.Context) {
	actor, ok := middleware.ActorFrom(c)
	if !ok {
		httpx.WriteError(c, httpx.Unauthorized("UNAUTHORIZED", "autentikasi diperlukan"))
		return
	}

	p := httpx.ParsePagination(c)
	filter := PengumumanFilter{
		Search: c.Query("search"),
	}

	items, meta, err := h.svc.ListPengumumanUser(c.Request.Context(), actor, filter, p)
	if err != nil {
		httpx.WriteError(c, err)
		return
	}

	httpx.List(c, items, meta)
}
