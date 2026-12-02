package am

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"splk-backend/internal/database"
	"splk-backend/internal/middleware"
	"splk-backend/internal/platform/httpx"
	"splk-backend/internal/platform/storage"
)

// DokumenInstrumenAM mewakili dokumen instrumen AM per periode.
type DokumenInstrumenAM struct {
	ID         int       `json:"id"`
	IDPeriode  *int      `json:"id_periode,omitempty"`
	Nama       string    `json:"nama"`
	Deskripsi  *string   `json:"deskripsi,omitempty"`
	Tipe       string    `json:"tipe"`
	Status     string    `json:"status"`
	FileURL    *string   `json:"file_url,omitempty"`
	FileNama   *string   `json:"file_nama,omitempty"`
	UploadedBy *int      `json:"uploaded_by,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// DokumenInstrumenHandler menangani unggah, daftar, unduh, dan hapus dokumen instrumen AM per periode.
type DokumenInstrumenHandler struct {
	pool           *pgxpool.Pool
	storage        storage.Storage
	maxUploadBytes int64
}

func NewDokumenInstrumenHandler(pool *pgxpool.Pool, st storage.Storage, maxUploadBytes int64) *DokumenInstrumenHandler {
	if maxUploadBytes <= 0 {
		maxUploadBytes = 10 * 1024 * 1024
	}
	return &DokumenInstrumenHandler{pool: pool, storage: st, maxUploadBytes: maxUploadBytes}
}

// ListDokumenInstrumen godoc
// @Summary Daftar Dokumen Instrumen AM per Periode
// @Tags AM - Dokumen Instrumen
// @Security BearerAuth
// @Produce json
// @Param id_periode query int false "Filter ID Periode"
// @Param search query string false "Cari nama/deskripsi instrumen"
// @Success 200 {object} httpx.SingleResponse{data=[]DokumenInstrumenAM}
// @Router /am/dokumen-instrumen [get]
func (h *DokumenInstrumenHandler) ListDokumenInstrumen(c *gin.Context) {
	query := `
		SELECT id, id_periode, nama, deskripsi, tipe, status, file_url, file_nama, uploaded_by, created_at, updated_at
		FROM dokumen_instrumen_am
		WHERE 1=1
	`
	var args []any
	idx := 1
	if v, _ := strconv.Atoi(c.Query("id_periode")); v > 0 {
		query += ` AND id_periode = $` + strconv.Itoa(idx)
		args = append(args, v)
		idx++
	}
	if s := strings.TrimSpace(c.Query("search")); s != "" {
		query += ` AND (nama ILIKE '%' || $` + strconv.Itoa(idx) + ` || '%' OR COALESCE(deskripsi,'') ILIKE '%' || $` + strconv.Itoa(idx) + ` || '%')`
		args = append(args, s)
		idx++
	}
	query += ` ORDER BY id DESC`

	rows, err := h.pool.Query(c.Request.Context(), query, args...)
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	defer rows.Close()

	items := []DokumenInstrumenAM{}
	for rows.Next() {
		var d DokumenInstrumenAM
		if err := rows.Scan(&d.ID, &d.IDPeriode, &d.Nama, &d.Deskripsi, &d.Tipe, &d.Status, &d.FileURL, &d.FileNama, &d.UploadedBy, &d.CreatedAt, &d.UpdatedAt); err != nil {
			httpx.WriteError(c, err)
			return
		}
		items = append(items, d)
	}
	httpx.OK(c, items)
}

// CreateDokumenInstrumen godoc
// @Summary Unggah/Tambah Dokumen Instrumen AM
// @Tags AM - Dokumen Instrumen
// @Security BearerAuth
// @Accept json,mpfd
// @Produce json
// @Success 201 {object} httpx.SingleResponse{data=DokumenInstrumenAM}
// @Router /admin/am/dokumen-instrumen [post]
func (h *DokumenInstrumenHandler) CreateDokumenInstrumen(c *gin.Context) {
	actor, _ := middleware.ActorFrom(c)
	var idPeriode *int
	var nama, tipe, status string
	var deskripsi, fileURL, fileNama *string

	ct := c.GetHeader("Content-Type")
	if strings.Contains(ct, "multipart/form-data") {
		nama = strings.TrimSpace(c.PostForm("nama"))
		if d := strings.TrimSpace(c.PostForm("deskripsi")); d != "" {
			deskripsi = &d
		}
		tipe = strings.ToUpper(strings.TrimSpace(c.PostForm("tipe")))
		status = strings.TrimSpace(c.PostForm("status"))
		if v, e := strconv.Atoi(c.PostForm("id_periode")); e == nil && v > 0 {
			idPeriode = &v
		}
		fileHeader, fErr := c.FormFile("file")
		if fErr == nil && fileHeader != nil {
			if fileHeader.Size > h.maxUploadBytes {
				httpx.WriteError(c, httpx.BadRequest("UKURAN_FILE_TERLALU_BESAR", "ukuran file melebihi batas maksimal"))
				return
			}
			f, openErr := fileHeader.Open()
			if openErr != nil {
				httpx.WriteError(c, httpx.BadRequest("BACA_FILE_GAGAL", "gagal membaca file instrumen"))
				return
			}
			defer f.Close()
			ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
			if tipe == "" && ext == ".docx" {
				tipe = "DOCX"
			}
			relPath := filepath.ToSlash(filepath.Join("instrumen_am", uuid.NewString()+ext))
			if h.storage != nil {
				if _, saveErr := h.storage.Save(c.Request.Context(), relPath, f); saveErr != nil {
					httpx.WriteError(c, saveErr)
					return
				}
			}
			orig := filepath.Base(fileHeader.Filename)
			fileURL = &relPath
			fileNama = &orig
		}
	} else {
		var body struct {
			IDPeriode *int    `json:"id_periode"`
			Nama      string  `json:"nama"`
			Deskripsi *string `json:"deskripsi"`
			Tipe      string  `json:"tipe"`
			Status    string  `json:"status"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			httpx.WriteError(c, httpx.BadRequest("VALIDASI_GAGAL", err.Error()))
			return
		}
		idPeriode = body.IDPeriode
		nama = strings.TrimSpace(body.Nama)
		deskripsi = body.Deskripsi
		tipe = strings.ToUpper(strings.TrimSpace(body.Tipe))
		status = strings.TrimSpace(body.Status)
	}

	if nama == "" {
		httpx.WriteError(c, httpx.BadRequest("VALIDASI_GAGAL", "nama dokumen instrumen wajib diisi"))
		return
	}
	if tipe == "" {
		tipe = "PDF"
	}
	if status == "" {
		status = "Tersedia"
	}

	var out DokumenInstrumenAM
	err := h.pool.QueryRow(c.Request.Context(), `
		INSERT INTO dokumen_instrumen_am (id_periode, nama, deskripsi, tipe, status, file_url, file_nama, uploaded_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, id_periode, nama, deskripsi, tipe, status, file_url, file_nama, uploaded_by, created_at, updated_at
	`, idPeriode, nama, deskripsi, tipe, status, fileURL, fileNama, actor.UserID).Scan(
		&out.ID, &out.IDPeriode, &out.Nama, &out.Deskripsi, &out.Tipe, &out.Status, &out.FileURL, &out.FileNama, &out.UploadedBy, &out.CreatedAt, &out.UpdatedAt,
	)
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	httpx.Created(c, out)
}

// DownloadDokumenInstrumen godoc
// @Summary Unduh Dokumen Instrumen AM
// @Tags AM - Dokumen Instrumen
// @Security BearerAuth
// @Produce octet-stream
// @Param id path int true "ID Dokumen Instrumen AM"
// @Success 200 {file} binary
// @Router /am/dokumen-instrumen/{id}/download [get]
func (h *DokumenInstrumenHandler) DownloadDokumenInstrumen(c *gin.Context) {
	id, ok := parsePositiveID(c, "id")
	if !ok {
		return
	}
	var fileURL, fileNama *string
	err := h.pool.QueryRow(c.Request.Context(), `SELECT file_url, file_nama FROM dokumen_instrumen_am WHERE id = $1`, id).Scan(&fileURL, &fileNama)
	if errors.Is(err, pgx.ErrNoRows) || fileURL == nil || *fileURL == "" {
		httpx.WriteError(c, httpx.NotFound("FILE_TIDAK_DITEMUKAN", "berkas dokumen instrumen tidak tersedia"))
		return
	}
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}

	rc, err := h.storage.Open(c.Request.Context(), *fileURL)
	if err != nil {
		httpx.WriteError(c, httpx.NotFound("FILE_TIDAK_DITEMUKAN", "berkas dokumen instrumen tidak ditemukan di storage"))
		return
	}
	defer rc.Close()

	name := "instrumen_am.pdf"
	if fileNama != nil && *fileNama != "" {
		name = *fileNama
	}
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%q", name))
	c.Status(http.StatusOK)
	_, _ = io.Copy(c.Writer, rc)
}

// DeleteDokumenInstrumen godoc
// @Summary Hapus Dokumen Instrumen AM
// @Tags AM - Dokumen Instrumen
// @Security BearerAuth
// @Produce json
// @Param id path int true "ID Dokumen Instrumen AM"
// @Success 200 {object} httpx.SingleResponse{data=map[string]string}
// @Router /admin/am/dokumen-instrumen/{id} [delete]
func (h *DokumenInstrumenHandler) DeleteDokumenInstrumen(c *gin.Context) {
	id, ok := parsePositiveID(c, "id")
	if !ok {
		return
	}
	var fileURL *string
	err := h.pool.QueryRow(c.Request.Context(), `SELECT file_url FROM dokumen_instrumen_am WHERE id = $1`, id).Scan(&fileURL)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.WriteError(c, httpx.NotFound("DOKUMEN_TIDAK_DITEMUKAN", "dokumen instrumen AM tidak ditemukan"))
		return
	}
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	if _, err := h.pool.Exec(c.Request.Context(), `DELETE FROM dokumen_instrumen_am WHERE id = $1`, id); err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	if fileURL != nil && *fileURL != "" && h.storage != nil {
		_ = h.storage.Delete(c.Request.Context(), *fileURL)
	}
	httpx.OK(c, gin.H{"message": "dokumen instrumen AM berhasil dihapus"})
}
