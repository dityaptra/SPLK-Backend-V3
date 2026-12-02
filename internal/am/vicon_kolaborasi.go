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

// --- 9. Vicon AM ---

type ViconAM struct {
	ID            int       `json:"id"`
	IDPeriode     *int      `json:"id_periode,omitempty"`
	Nama          string    `json:"nama"`
	TanggalJadwal string    `json:"tanggal_jadwal"`
	LinkVicon     string    `json:"link_vicon"`
	LinkRecording *string   `json:"link_recording,omitempty"`
	CreatedBy     *int      `json:"created_by,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type ViconRequest struct {
	IDPeriode     *int    `json:"id_periode,omitempty"`
	Nama          string  `json:"nama" binding:"required,max=200"`
	TanggalJadwal string  `json:"tanggal_jadwal" binding:"required,max=100"`
	LinkVicon     string  `json:"link_vicon" binding:"required"`
	LinkRecording *string `json:"link_recording,omitempty"`
}

// --- 10. Ruang Kolaboratif AM ---

type RuangKolaboratifAM struct {
	ID               int       `json:"id"`
	IDPesertaProgram *int      `json:"id_peserta_program,omitempty"`
	Judul            string    `json:"judul"`
	CreatedBy        int       `json:"created_by"`
	CreatedAt        time.Time `json:"created_at"`
}

type CreateRuangRequest struct {
	IDPesertaProgram *int   `json:"id_peserta_program,omitempty"`
	Judul            string `json:"judul" binding:"required,max=150"`
}

type PesanKolaboratifAM struct {
	ID           int       `json:"id"`
	IDRuang      int       `json:"id_ruang"`
	IDPengirim   int       `json:"id_pengirim"`
	NamaPengirim string    `json:"nama_pengirim,omitempty"`
	IsiPesan     string    `json:"isi_pesan"`
	LampiranURL  *string   `json:"lampiran_url,omitempty"`
	LampiranNama *string   `json:"lampiran_nama,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
}

// ViconKolaborasiHandler menangani Vicon AM dan Ruang Kolaboratif AM.
type ViconKolaborasiHandler struct {
	pool           *pgxpool.Pool
	storage        storage.Storage
	maxUploadBytes int64
}

func NewViconKolaborasiHandler(pool *pgxpool.Pool, st storage.Storage, maxUploadBytes int64) *ViconKolaborasiHandler {
	if maxUploadBytes <= 0 {
		maxUploadBytes = 10 * 1024 * 1024
	}
	return &ViconKolaborasiHandler{pool: pool, storage: st, maxUploadBytes: maxUploadBytes}
}

// ListVicon godoc
// @Summary Daftar Jadwal & Tautan Vicon AM
// @Tags AM - Vicon
// @Security BearerAuth
// @Produce json
// @Param id_periode query int false "Filter ID Periode"
// @Param search query string false "Cari nama kegiatan vicon"
// @Success 200 {object} httpx.SingleResponse{data=[]ViconAM}
// @Router /am/vicon [get]
func (h *ViconKolaborasiHandler) ListVicon(c *gin.Context) {
	query := `SELECT id, id_periode, nama, tanggal_jadwal, link_vicon, link_recording, created_by, created_at, updated_at FROM vicon_am WHERE 1=1`
	var args []any
	idx := 1
	if v, _ := strconv.Atoi(c.Query("id_periode")); v > 0 {
		query += ` AND id_periode = $` + strconv.Itoa(idx)
		args = append(args, v)
		idx++
	}
	if s := strings.TrimSpace(c.Query("search")); s != "" {
		query += ` AND nama ILIKE '%' || $` + strconv.Itoa(idx) + ` || '%'`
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

	items := []ViconAM{}
	for rows.Next() {
		var v ViconAM
		if err := rows.Scan(&v.ID, &v.IDPeriode, &v.Nama, &v.TanggalJadwal, &v.LinkVicon, &v.LinkRecording, &v.CreatedBy, &v.CreatedAt, &v.UpdatedAt); err != nil {
			httpx.WriteError(c, err)
			return
		}
		items = append(items, v)
	}
	httpx.OK(c, items)
}

// CreateVicon godoc
// @Summary Tambah Jadwal Vicon AM
// @Tags AM - Vicon
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body ViconRequest true "Data Vicon AM"
// @Success 201 {object} httpx.SingleResponse{data=ViconAM}
// @Router /admin/am/vicon [post]
func (h *ViconKolaborasiHandler) CreateVicon(c *gin.Context) {
	actor, _ := middleware.ActorFrom(c)
	var req ViconRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, httpx.BadRequest("VALIDASI_GAGAL", err.Error()))
		return
	}
	var out ViconAM
	err := h.pool.QueryRow(c.Request.Context(), `
		INSERT INTO vicon_am (id_periode, nama, tanggal_jadwal, link_vicon, link_recording, created_by)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, id_periode, nama, tanggal_jadwal, link_vicon, link_recording, created_by, created_at, updated_at
	`, req.IDPeriode, strings.TrimSpace(req.Nama), strings.TrimSpace(req.TanggalJadwal), strings.TrimSpace(req.LinkVicon), req.LinkRecording, actor.UserID).Scan(
		&out.ID, &out.IDPeriode, &out.Nama, &out.TanggalJadwal, &out.LinkVicon, &out.LinkRecording, &out.CreatedBy, &out.CreatedAt, &out.UpdatedAt,
	)
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	httpx.Created(c, out)
}

// UpdateVicon godoc
// @Summary Ubah Jadwal Vicon AM
// @Tags AM - Vicon
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path int true "ID Vicon"
// @Param request body ViconRequest true "Data Vicon AM"
// @Success 200 {object} httpx.SingleResponse{data=ViconAM}
// @Router /admin/am/vicon/{id} [put]
func (h *ViconKolaborasiHandler) UpdateVicon(c *gin.Context) {
	id, ok := parsePositiveID(c, "id")
	if !ok {
		return
	}
	var req ViconRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, httpx.BadRequest("VALIDASI_GAGAL", err.Error()))
		return
	}
	var out ViconAM
	err := h.pool.QueryRow(c.Request.Context(), `
		UPDATE vicon_am
		SET id_periode = $1, nama = $2, tanggal_jadwal = $3, link_vicon = $4, link_recording = $5, updated_at = CURRENT_TIMESTAMP
		WHERE id = $6
		RETURNING id, id_periode, nama, tanggal_jadwal, link_vicon, link_recording, created_by, created_at, updated_at
	`, req.IDPeriode, strings.TrimSpace(req.Nama), strings.TrimSpace(req.TanggalJadwal), strings.TrimSpace(req.LinkVicon), req.LinkRecording, id).Scan(
		&out.ID, &out.IDPeriode, &out.Nama, &out.TanggalJadwal, &out.LinkVicon, &out.LinkRecording, &out.CreatedBy, &out.CreatedAt, &out.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.WriteError(c, httpx.NotFound("VICON_TIDAK_DITEMUKAN", "jadwal vicon AM tidak ditemukan"))
		return
	}
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	httpx.OK(c, out)
}

// DeleteVicon godoc
// @Summary Hapus Jadwal Vicon AM
// @Tags AM - Vicon
// @Security BearerAuth
// @Produce json
// @Param id path int true "ID Vicon"
// @Success 200 {object} httpx.SingleResponse{data=map[string]string}
// @Router /admin/am/vicon/{id} [delete]
func (h *ViconKolaborasiHandler) DeleteVicon(c *gin.Context) {
	id, ok := parsePositiveID(c, "id")
	if !ok {
		return
	}
	tag, err := h.pool.Exec(c.Request.Context(), `DELETE FROM vicon_am WHERE id = $1`, id)
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.WriteError(c, httpx.NotFound("VICON_TIDAK_DITEMUKAN", "jadwal vicon AM tidak ditemukan"))
		return
	}
	httpx.OK(c, gin.H{"message": "jadwal vicon AM berhasil dihapus"})
}

// ListRuang godoc
// @Summary Daftar Percakapan Ruang Kolaboratif AM
// @Tags AM - Ruang Kolaboratif
// @Security BearerAuth
// @Produce json
// @Param id_peserta_program query int false "Filter ID Peserta Program"
// @Success 200 {object} httpx.SingleResponse{data=[]RuangKolaboratifAM}
// @Router /am/ruang-kolaboratif [get]
func (h *ViconKolaborasiHandler) ListRuang(c *gin.Context) {
	query := `SELECT id, id_peserta_program, judul, created_by, created_at FROM ruang_kolaboratif_am`
	var args []any
	if v, _ := strconv.Atoi(c.Query("id_peserta_program")); v > 0 {
		query += ` WHERE id_peserta_program = $1`
		args = append(args, v)
	}
	query += ` ORDER BY id DESC`

	rows, err := h.pool.Query(c.Request.Context(), query, args...)
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	defer rows.Close()
	items := []RuangKolaboratifAM{}
	for rows.Next() {
		var r RuangKolaboratifAM
		if err := rows.Scan(&r.ID, &r.IDPesertaProgram, &r.Judul, &r.CreatedBy, &r.CreatedAt); err != nil {
			httpx.WriteError(c, err)
			return
		}
		items = append(items, r)
	}
	httpx.OK(c, items)
}

// CreateRuang godoc
// @Summary Buat Percakapan Ruang Kolaboratif AM
// @Tags AM - Ruang Kolaboratif
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body CreateRuangRequest true "Data ruang kolaboratif"
// @Success 201 {object} httpx.SingleResponse{data=RuangKolaboratifAM}
// @Router /am/ruang-kolaboratif [post]
func (h *ViconKolaborasiHandler) CreateRuang(c *gin.Context) {
	actor, _ := middleware.ActorFrom(c)
	var req CreateRuangRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, httpx.BadRequest("VALIDASI_GAGAL", err.Error()))
		return
	}
	var out RuangKolaboratifAM
	err := h.pool.QueryRow(c.Request.Context(), `
		INSERT INTO ruang_kolaboratif_am (id_peserta_program, judul, created_by)
		VALUES ($1, $2, $3)
		RETURNING id, id_peserta_program, judul, created_by, created_at
	`, req.IDPesertaProgram, strings.TrimSpace(req.Judul), actor.UserID).Scan(
		&out.ID, &out.IDPesertaProgram, &out.Judul, &out.CreatedBy, &out.CreatedAt,
	)
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	httpx.Created(c, out)
}

// ListPesan godoc
// @Summary Daftar Pesan pada Ruang Kolaboratif AM
// @Tags AM - Ruang Kolaboratif
// @Security BearerAuth
// @Produce json
// @Param id path int true "ID Ruang Kolaboratif"
// @Success 200 {object} httpx.SingleResponse{data=[]PesanKolaboratifAM}
// @Router /am/ruang-kolaboratif/{id}/pesan [get]
func (h *ViconKolaborasiHandler) ListPesan(c *gin.Context) {
	idRuang, ok := parsePositiveID(c, "id")
	if !ok {
		return
	}
	rows, err := h.pool.Query(c.Request.Context(), `
		SELECT pk.id, pk.id_ruang, pk.id_pengirim,
		       COALESCE(m.nama, d.nama, pl.nama, u.username),
		       pk.isi_pesan, pk.lampiran_url, pk.lampiran_nama, pk.created_at
		FROM pesan_kolaboratif_am pk
		JOIN users u ON pk.id_pengirim = u.id
		LEFT JOIN mahasiswa m ON m.id_user = u.id
		LEFT JOIN dosen d ON d.id_user = u.id
		LEFT JOIN pembimbing_lapangan pl ON pl.id_user = u.id
		WHERE pk.id_ruang = $1
		ORDER BY pk.created_at ASC, pk.id ASC
	`, idRuang)
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	defer rows.Close()
	items := []PesanKolaboratifAM{}
	for rows.Next() {
		var p PesanKolaboratifAM
		if err := rows.Scan(&p.ID, &p.IDRuang, &p.IDPengirim, &p.NamaPengirim, &p.IsiPesan, &p.LampiranURL, &p.LampiranNama, &p.CreatedAt); err != nil {
			httpx.WriteError(c, err)
			return
		}
		items = append(items, p)
	}
	httpx.OK(c, items)
}

// CreatePesan godoc
// @Summary Kirim Pesan & Lampiran pada Ruang Kolaboratif AM
// @Tags AM - Ruang Kolaboratif
// @Security BearerAuth
// @Accept json,mpfd
// @Produce json
// @Param id path int true "ID Ruang Kolaboratif"
// @Success 201 {object} httpx.SingleResponse{data=PesanKolaboratifAM}
// @Router /am/ruang-kolaboratif/{id}/pesan [post]
func (h *ViconKolaborasiHandler) CreatePesan(c *gin.Context) {
	actor, _ := middleware.ActorFrom(c)
	idRuang, ok := parsePositiveID(c, "id")
	if !ok {
		return
	}

	var isi string
	var lampURL, lampNama *string
	ct := c.GetHeader("Content-Type")
	if strings.Contains(ct, "multipart/form-data") {
		isi = strings.TrimSpace(c.PostForm("isi_pesan"))
		fileHeader, fErr := c.FormFile("lampiran")
		if fErr == nil && fileHeader != nil {
			if fileHeader.Size > h.maxUploadBytes {
				httpx.WriteError(c, httpx.BadRequest("UKURAN_FILE_TERLALU_BESAR", "ukuran lampiran melebihi batas maksimal"))
				return
			}
			f, openErr := fileHeader.Open()
			if openErr != nil {
				httpx.WriteError(c, httpx.BadRequest("BACA_FILE_GAGAL", "gagal membaca lampiran"))
				return
			}
			defer f.Close()
			ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
			relPath := filepath.ToSlash(filepath.Join("kolaborasi_am", uuid.NewString()+ext))
			if h.storage != nil {
				if _, saveErr := h.storage.Save(c.Request.Context(), relPath, f); saveErr != nil {
					httpx.WriteError(c, saveErr)
					return
				}
			}
			orig := filepath.Base(fileHeader.Filename)
			lampURL = &relPath
			lampNama = &orig
		}
	} else {
		var body struct {
			IsiPesan string `json:"isi_pesan"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			httpx.WriteError(c, httpx.BadRequest("VALIDASI_GAGAL", err.Error()))
			return
		}
		isi = strings.TrimSpace(body.IsiPesan)
	}

	if isi == "" && lampURL == nil {
		httpx.WriteError(c, httpx.BadRequest("PESAN_KOSONG", "isi_pesan atau lampiran wajib diisi"))
		return
	}

	var out PesanKolaboratifAM
	err := h.pool.QueryRow(c.Request.Context(), `
		INSERT INTO pesan_kolaboratif_am (id_ruang, id_pengirim, isi_pesan, lampiran_url, lampiran_nama)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, id_ruang, id_pengirim, isi_pesan, lampiran_url, lampiran_nama, created_at
	`, idRuang, actor.UserID, isi, lampURL, lampNama).Scan(
		&out.ID, &out.IDRuang, &out.IDPengirim, &out.IsiPesan, &out.LampiranURL, &out.LampiranNama, &out.CreatedAt,
	)
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	httpx.Created(c, out)
}

// DownloadLampiranPesan godoc
// @Summary Unduh Lampiran Pesan Kolaboratif AM
// @Tags AM - Ruang Kolaboratif
// @Security BearerAuth
// @Produce octet-stream
// @Param msgId path int true "ID Pesan"
// @Success 200 {file} binary
// @Router /am/pesan-kolaboratif/{msgId}/lampiran [get]
func (h *ViconKolaborasiHandler) DownloadLampiranPesan(c *gin.Context) {
	msgID, ok := parsePositiveID(c, "msgId")
	if !ok {
		return
	}
	var lampURL, lampNama *string
	err := h.pool.QueryRow(c.Request.Context(), `SELECT lampiran_url, lampiran_nama FROM pesan_kolaboratif_am WHERE id = $1`, msgID).Scan(&lampURL, &lampNama)
	if errors.Is(err, pgx.ErrNoRows) || lampURL == nil || *lampURL == "" {
		httpx.WriteError(c, httpx.NotFound("LAMPIRAN_TIDAK_DITEMUKAN", "lampiran pesan tidak ditemukan"))
		return
	}
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}

	rc, err := h.storage.Open(c.Request.Context(), *lampURL)
	if err != nil {
		httpx.WriteError(c, httpx.NotFound("FILE_TIDAK_DITEMUKAN", "berkas lampiran tidak ditemukan di storage"))
		return
	}
	defer rc.Close()

	name := "lampiran"
	if lampNama != nil && *lampNama != "" {
		name = *lampNama
	}
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%q", name))
	c.Status(http.StatusOK)
	_, _ = io.Copy(c.Writer, rc)
}
