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

const (
	PiagamStatusTersedia       = "tersedia"
	PiagamStatusMenungguTerbit = "menunggu_terbit"
)

// PiagamAM mewakili piagam penghargaan atau sertifikat pembimbingan Guru Pamong / Kepala Sekolah AM.
type PiagamAM struct {
	ID                   int       `json:"id"`
	IDPembimbingLapangan *int      `json:"id_pembimbing_lapangan,omitempty"`
	IDTempatProgram      *int      `json:"id_tempat_program,omitempty"`
	IDPeriode            *int      `json:"id_periode,omitempty"`
	Judul                string    `json:"judul"`
	NomorPiagam          string    `json:"nomor_piagam"`
	SekolahMitra         string    `json:"sekolah_mitra"`
	Periode              string    `json:"periode"`
	TanggalTerbit        *string   `json:"tanggal_terbit"`
	Status               string    `json:"status"`
	FileURL              *string   `json:"file_url,omitempty"`
	FileNama             *string   `json:"file_nama,omitempty"`
	CanDownload          bool      `json:"can_download"`
	UploadedBy           *int      `json:"uploaded_by,omitempty"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

// PiagamSummary menyimpan ringkasan kartu statistik pada halaman Unduh Piagam Guru Pamong.
type PiagamSummary struct {
	TotalPiagam    int `json:"total_piagam"`
	SiapDiunduh    int `json:"siap_diunduh"`
	MenungguTerbit int `json:"menunggu_terbit"`
}

// ListPiagamResponse menggabungkan ringkasan statistik dan daftar piagam AM.
type ListPiagamResponse struct {
	Summary PiagamSummary `json:"summary"`
	Items   []PiagamAM    `json:"items"`
}

// PiagamHandler menangani pengelolaan, daftar, dan pengunduhan piagam Guru Pamong AM.
type PiagamHandler struct {
	pool           *pgxpool.Pool
	storage        storage.Storage
	maxUploadBytes int64
}

func NewPiagamHandler(pool *pgxpool.Pool, st storage.Storage, maxUploadBytes int64) *PiagamHandler {
	if maxUploadBytes <= 0 {
		maxUploadBytes = 10 * 1024 * 1024
	}
	return &PiagamHandler{pool: pool, storage: st, maxUploadBytes: maxUploadBytes}
}

func normalizePiagamStatus(status string, hasFile bool) (string, error) {
	s := strings.ToLower(strings.TrimSpace(status))
	if s == "" {
		if hasFile {
			return PiagamStatusTersedia, nil
		}
		return PiagamStatusMenungguTerbit, nil
	}
	if s != PiagamStatusTersedia && s != PiagamStatusMenungguTerbit {
		return "", httpx.Unprocessable("STATUS_PIAGAM_TIDAK_VALID", "status piagam harus tersedia atau menunggu_terbit")
	}
	return s, nil
}

func (h *PiagamHandler) saveUploadedPiagam(c *gin.Context) (*string, *string, error) {
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		if errors.Is(err, http.ErrMissingFile) {
			return nil, nil, nil
		}
		return nil, nil, httpx.BadRequest("FILE_TIDAK_VALID", "berkas piagam gagal dibaca")
	}
	defer file.Close()

	if header.Size > h.maxUploadBytes {
		return nil, nil, httpx.BadRequest("UKURAN_FILE_TERLALU_BESAR", "ukuran file melebihi batas maksimal")
	}
	ext := strings.ToLower(filepath.Ext(header.Filename))
	key := fmt.Sprintf("am/piagam/%s%s", uuid.New().String(), ext)
	if h.storage != nil {
		if _, err := h.storage.Save(c.Request.Context(), key, file); err != nil {
			return nil, nil, httpx.Internal("gagal menyimpan file piagam")
		}
	}
	origName := filepath.Base(header.Filename)
	return &key, &origName, nil
}

// ListPiagam godoc
// @Summary Daftar & Ringkasan Piagam Guru Pamong AM
// @Tags AM - Piagam
// @Security BearerAuth
// @Produce json
// @Param search query string false "Cari judul piagam, nomor, atau sekolah mitra"
// @Param status query string false "Filter status (tersedia | menunggu_terbit)"
// @Param id_periode query int false "Filter ID Periode"
// @Param id_tempat_program query int false "Filter ID Sekolah Mitra"
// @Success 200 {object} httpx.SingleResponse{data=ListPiagamResponse}
// @Router /am/piagam [get]
func (h *PiagamHandler) ListPiagam(c *gin.Context) {
	actor, _ := middleware.ActorFrom(c)

	baseWhere := ` WHERE 1=1`
	var args []any
	idx := 1

	// Jika pemanggil adalah pembimbing lapangan (bukan admin/pegawai), batasi ke piagam miliknya atau sekolahnya.
	if !actor.HasRole("admin", "pegawai") && actor.HasRole("pembimbing_lapangan") {
		var plID, tempatID int
		err := h.pool.QueryRow(c.Request.Context(), `SELECT id, id_tempat_program FROM pembimbing_lapangan WHERE id_user = $1`, actor.UserID).Scan(&plID, &tempatID)
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.OK(c, ListPiagamResponse{Items: []PiagamAM{}})
			return
		}
		if err != nil {
			httpx.WriteError(c, database.MapError(err))
			return
		}
		baseWhere += fmt.Sprintf(` AND (p.id_pembimbing_lapangan = $%d OR (p.id_pembimbing_lapangan IS NULL AND p.id_tempat_program = $%d))`, idx, idx+1)
		args = append(args, plID, tempatID)
		idx += 2
	}

	if v, _ := strconv.Atoi(c.Query("id_periode")); v > 0 {
		baseWhere += ` AND p.id_periode = $` + strconv.Itoa(idx)
		args = append(args, v)
		idx++
	}
	if v, _ := strconv.Atoi(c.Query("id_tempat_program")); v > 0 {
		baseWhere += ` AND p.id_tempat_program = $` + strconv.Itoa(idx)
		args = append(args, v)
		idx++
	}
	if s := strings.TrimSpace(c.Query("search")); s != "" {
		baseWhere += fmt.Sprintf(` AND (p.judul ILIKE '%%' || $%d || '%%' OR p.nomor_piagam ILIKE '%%' || $%d || '%%' OR COALESCE(NULLIF(p.sekolah_mitra, ''), tp.nama, '') ILIKE '%%' || $%d || '%%' OR COALESCE(NULLIF(p.nama_periode, ''), per.nama_periode, '') ILIKE '%%' || $%d || '%%')`, idx, idx, idx, idx)
		args = append(args, s)
		idx++
	}

	// Hitung ringkasan sesuai filter pencarian (tanpa filter status) agar card statistik tetap akurat.
	var summary PiagamSummary
	summaryQuery := `
		SELECT
			COUNT(*)::int,
			COUNT(*) FILTER (WHERE p.status = 'tersedia')::int,
			COUNT(*) FILTER (WHERE p.status = 'menunggu_terbit')::int
		FROM piagam_am p
		LEFT JOIN tempat_program tp ON p.id_tempat_program = tp.id
		LEFT JOIN periode per ON p.id_periode = per.id
	` + baseWhere
	if err := h.pool.QueryRow(c.Request.Context(), summaryQuery, args...).Scan(&summary.TotalPiagam, &summary.SiapDiunduh, &summary.MenungguTerbit); err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}

	listWhere := baseWhere
	listArgs := append([]any(nil), args...)
	if st := strings.TrimSpace(c.Query("status")); st != "" && strings.ToLower(st) != "semua" {
		listWhere += ` AND p.status = $` + strconv.Itoa(idx)
		listArgs = append(listArgs, strings.ToLower(st))
	}

	listQuery := `
		SELECT
			p.id,
			p.id_pembimbing_lapangan,
			p.id_tempat_program,
			p.id_periode,
			p.judul,
			p.nomor_piagam,
			COALESCE(NULLIF(p.sekolah_mitra, ''), tp.nama, '') AS sekolah_mitra,
			COALESCE(NULLIF(p.nama_periode, ''), per.nama_periode, '') AS periode,
			TO_CHAR(p.tanggal_terbit, 'YYYY-MM-DD') AS tanggal_terbit,
			p.status,
			p.file_url,
			p.file_nama,
			(p.status = 'tersedia' AND COALESCE(p.file_url, '') <> '') AS can_download,
			p.uploaded_by,
			p.created_at,
			p.updated_at
		FROM piagam_am p
		LEFT JOIN tempat_program tp ON p.id_tempat_program = tp.id
		LEFT JOIN periode per ON p.id_periode = per.id
	` + listWhere + ` ORDER BY p.id DESC`

	rows, err := h.pool.Query(c.Request.Context(), listQuery, listArgs...)
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	defer rows.Close()

	items := []PiagamAM{}
	for rows.Next() {
		var it PiagamAM
		if err := rows.Scan(
			&it.ID, &it.IDPembimbingLapangan, &it.IDTempatProgram, &it.IDPeriode,
			&it.Judul, &it.NomorPiagam, &it.SekolahMitra, &it.Periode,
			&it.TanggalTerbit, &it.Status, &it.FileURL, &it.FileNama,
			&it.CanDownload, &it.UploadedBy, &it.CreatedAt, &it.UpdatedAt,
		); err != nil {
			httpx.WriteError(c, database.MapError(err))
			return
		}
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}

	httpx.OK(c, ListPiagamResponse{
		Summary: summary,
		Items:   items,
	})
}

type piagamPayload struct {
	IDPembimbingLapangan *int    `json:"id_pembimbing_lapangan"`
	IDTempatProgram      *int    `json:"id_tempat_program"`
	IDPeriode            *int    `json:"id_periode"`
	Judul                string  `json:"judul"`
	NomorPiagam          string  `json:"nomor_piagam"`
	SekolahMitra         *string `json:"sekolah_mitra"`
	Periode              *string `json:"periode"`
	TanggalTerbit        *string `json:"tanggal_terbit"`
	Status               string  `json:"status"`
}

func parseOptionalIntForm(val string) *int {
	if v, err := strconv.Atoi(strings.TrimSpace(val)); err == nil && v > 0 {
		return &v
	}
	return nil
}

func parseOptionalStringPtr(val string) *string {
	s := strings.TrimSpace(val)
	if s == "" {
		return nil
	}
	return &s
}

// CreatePiagam godoc
// @Summary Buat / Unggah Piagam Guru Pamong AM
// @Tags AM - Piagam
// @Security BearerAuth
// @Accept mpfd
// @Produce json
// @Param judul formData string true "Judul piagam"
// @Param nomor_piagam formData string true "Nomor piagam"
// @Param id_pembimbing_lapangan formData int false "ID Pembimbing Lapangan"
// @Param id_tempat_program formData int false "ID Sekolah Mitra"
// @Param id_periode formData int false "ID Periode"
// @Param sekolah_mitra formData string false "Nama sekolah mitra"
// @Param periode formData string false "Label periode"
// @Param tanggal_terbit formData string false "Tanggal terbit (YYYY-MM-DD)"
// @Param status formData string false "Status (tersedia | menunggu_terbit)"
// @Param file formData file false "Berkas PDF/gambar piagam"
// @Success 201 {object} httpx.SingleResponse{data=PiagamAM}
// @Router /admin/am/piagam [post]
func (h *PiagamHandler) CreatePiagam(c *gin.Context) {
	actor, _ := middleware.ActorFrom(c)

	var p piagamPayload
	var fileURL, fileNama *string

	ct := c.ContentType()
	if strings.HasPrefix(ct, "multipart/form-data") {
		p.IDPembimbingLapangan = parseOptionalIntForm(c.PostForm("id_pembimbing_lapangan"))
		p.IDTempatProgram = parseOptionalIntForm(c.PostForm("id_tempat_program"))
		p.IDPeriode = parseOptionalIntForm(c.PostForm("id_periode"))
		p.Judul = strings.TrimSpace(c.PostForm("judul"))
		p.NomorPiagam = strings.TrimSpace(c.PostForm("nomor_piagam"))
		p.SekolahMitra = parseOptionalStringPtr(c.PostForm("sekolah_mitra"))
		p.Periode = parseOptionalStringPtr(c.PostForm("periode"))
		p.TanggalTerbit = parseOptionalStringPtr(c.PostForm("tanggal_terbit"))
		p.Status = strings.TrimSpace(c.PostForm("status"))

		var err error
		fileURL, fileNama, err = h.saveUploadedPiagam(c)
		if err != nil {
			httpx.WriteError(c, err)
			return
		}
	} else {
		if err := c.ShouldBindJSON(&p); err != nil {
			httpx.WriteError(c, httpx.BadRequest("VALIDASI_GAGAL", err.Error()))
			return
		}
		p.Judul = strings.TrimSpace(p.Judul)
		p.NomorPiagam = strings.TrimSpace(p.NomorPiagam)
	}

	if p.Judul == "" || p.NomorPiagam == "" {
		httpx.WriteError(c, httpx.BadRequest("VALIDASI_GAGAL", "judul dan nomor_piagam wajib diisi"))
		return
	}

	status, err := normalizePiagamStatus(p.Status, fileURL != nil)
	if err != nil {
		httpx.WriteError(c, err)
		return
	}

	var id int
	err = h.pool.QueryRow(c.Request.Context(), `
		INSERT INTO piagam_am (
			id_pembimbing_lapangan, id_tempat_program, id_periode,
			judul, nomor_piagam, sekolah_mitra, nama_periode, tanggal_terbit,
			status, file_url, file_nama, uploaded_by
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, NULLIF($8, '')::date, $9, $10, $11, $12)
		RETURNING id
	`, p.IDPembimbingLapangan, p.IDTempatProgram, p.IDPeriode,
		p.Judul, p.NomorPiagam, p.SekolahMitra, p.Periode, p.TanggalTerbit,
		status, fileURL, fileNama, actor.UserID,
	).Scan(&id)
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}

	out, err := h.getPiagamByID(c, id)
	if err != nil {
		httpx.WriteError(c, err)
		return
	}
	httpx.Created(c, out)
}

func (h *PiagamHandler) getPiagamByID(c *gin.Context, id int) (*PiagamAM, error) {
	var it PiagamAM
	err := h.pool.QueryRow(c.Request.Context(), `
		SELECT
			p.id,
			p.id_pembimbing_lapangan,
			p.id_tempat_program,
			p.id_periode,
			p.judul,
			p.nomor_piagam,
			COALESCE(NULLIF(p.sekolah_mitra, ''), tp.nama, '') AS sekolah_mitra,
			COALESCE(NULLIF(p.nama_periode, ''), per.nama_periode, '') AS periode,
			TO_CHAR(p.tanggal_terbit, 'YYYY-MM-DD') AS tanggal_terbit,
			p.status,
			p.file_url,
			p.file_nama,
			(p.status = 'tersedia' AND COALESCE(p.file_url, '') <> '') AS can_download,
			p.uploaded_by,
			p.created_at,
			p.updated_at
		FROM piagam_am p
		LEFT JOIN tempat_program tp ON p.id_tempat_program = tp.id
		LEFT JOIN periode per ON p.id_periode = per.id
		WHERE p.id = $1
	`, id).Scan(
		&it.ID, &it.IDPembimbingLapangan, &it.IDTempatProgram, &it.IDPeriode,
		&it.Judul, &it.NomorPiagam, &it.SekolahMitra, &it.Periode,
		&it.TanggalTerbit, &it.Status, &it.FileURL, &it.FileNama,
		&it.CanDownload, &it.UploadedBy, &it.CreatedAt, &it.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, httpx.NotFound("PIAGAM_TIDAK_DITEMUKAN", "piagam AM tidak ditemukan")
	}
	if err != nil {
		return nil, database.MapError(err)
	}
	return &it, nil
}

// UpdatePiagam godoc
// @Summary Perbarui / Terbitkan Piagam Guru Pamong AM
// @Tags AM - Piagam
// @Security BearerAuth
// @Accept mpfd
// @Produce json
// @Param id path int true "ID Piagam AM"
// @Param file formData file false "Berkas PDF/gambar piagam baru"
// @Success 200 {object} httpx.SingleResponse{data=PiagamAM}
// @Router /admin/am/piagam/{id} [put]
func (h *PiagamHandler) UpdatePiagam(c *gin.Context) {
	id, ok := parsePositiveID(c, "id")
	if !ok {
		return
	}
	existing, err := h.getPiagamByID(c, id)
	if err != nil {
		httpx.WriteError(c, err)
		return
	}

	var p piagamPayload
	var newFileURL, newFileNama *string

	ct := c.ContentType()
	if strings.HasPrefix(ct, "multipart/form-data") {
		p.IDPembimbingLapangan = parseOptionalIntForm(c.PostForm("id_pembimbing_lapangan"))
		p.IDTempatProgram = parseOptionalIntForm(c.PostForm("id_tempat_program"))
		p.IDPeriode = parseOptionalIntForm(c.PostForm("id_periode"))
		p.Judul = strings.TrimSpace(c.PostForm("judul"))
		p.NomorPiagam = strings.TrimSpace(c.PostForm("nomor_piagam"))
		p.SekolahMitra = parseOptionalStringPtr(c.PostForm("sekolah_mitra"))
		p.Periode = parseOptionalStringPtr(c.PostForm("periode"))
		p.TanggalTerbit = parseOptionalStringPtr(c.PostForm("tanggal_terbit"))
		p.Status = strings.TrimSpace(c.PostForm("status"))

		newFileURL, newFileNama, err = h.saveUploadedPiagam(c)
		if err != nil {
			httpx.WriteError(c, err)
			return
		}
	} else {
		if err := c.ShouldBindJSON(&p); err != nil {
			httpx.WriteError(c, httpx.BadRequest("VALIDASI_GAGAL", err.Error()))
			return
		}
		p.Judul = strings.TrimSpace(p.Judul)
		p.NomorPiagam = strings.TrimSpace(p.NomorPiagam)
	}

	if p.Judul == "" {
		p.Judul = existing.Judul
	}
	if p.NomorPiagam == "" {
		p.NomorPiagam = existing.NomorPiagam
	}
	if p.IDPembimbingLapangan == nil {
		p.IDPembimbingLapangan = existing.IDPembimbingLapangan
	}
	if p.IDTempatProgram == nil {
		p.IDTempatProgram = existing.IDTempatProgram
	}
	if p.IDPeriode == nil {
		p.IDPeriode = existing.IDPeriode
	}
	if p.TanggalTerbit == nil {
		p.TanggalTerbit = existing.TanggalTerbit
	}

	fileURL := existing.FileURL
	fileNama := existing.FileNama
	if newFileURL != nil {
		if existing.FileURL != nil && *existing.FileURL != "" {
			_ = h.storage.Delete(c.Request.Context(), *existing.FileURL)
		}
		fileURL = newFileURL
		fileNama = newFileNama
	}

	status := existing.Status
	if p.Status != "" || newFileURL != nil {
		var errNorm error
		status, errNorm = normalizePiagamStatus(p.Status, fileURL != nil)
		if errNorm != nil {
			httpx.WriteError(c, errNorm)
			return
		}
	}

	_, err = h.pool.Exec(c.Request.Context(), `
		UPDATE piagam_am
		SET id_pembimbing_lapangan = $1,
		    id_tempat_program = $2,
		    id_periode = $3,
		    judul = $4,
		    nomor_piagam = $5,
		    sekolah_mitra = COALESCE($6, sekolah_mitra),
		    nama_periode = COALESCE($7, nama_periode),
		    tanggal_terbit = NULLIF($8, '')::date,
		    status = $9,
		    file_url = $10,
		    file_nama = $11,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = $12
	`, p.IDPembimbingLapangan, p.IDTempatProgram, p.IDPeriode, p.Judul, p.NomorPiagam,
		p.SekolahMitra, p.Periode, p.TanggalTerbit, status, fileURL, fileNama, id)
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}

	out, err := h.getPiagamByID(c, id)
	if err != nil {
		httpx.WriteError(c, err)
		return
	}
	httpx.OK(c, out)
}

// DownloadPiagam godoc
// @Summary Unduh Berkas Piagam Guru Pamong AM
// @Tags AM - Piagam
// @Security BearerAuth
// @Produce octet-stream
// @Param id path int true "ID Piagam AM"
// @Success 200 {file} binary
// @Router /am/piagam/{id}/download [get]
func (h *PiagamHandler) DownloadPiagam(c *gin.Context) {
	id, ok := parsePositiveID(c, "id")
	if !ok {
		return
	}
	actor, _ := middleware.ActorFrom(c)

	var plIDTarget, tempatIDTarget *int
	var status string
	var fileURL, fileNama *string
	err := h.pool.QueryRow(c.Request.Context(), `
		SELECT id_pembimbing_lapangan, id_tempat_program, status, file_url, file_nama
		FROM piagam_am
		WHERE id = $1
	`, id).Scan(&plIDTarget, &tempatIDTarget, &status, &fileURL, &fileNama)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.WriteError(c, httpx.NotFound("PIAGAM_TIDAK_DITEMUKAN", "piagam AM tidak ditemukan"))
		return
	}
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}

	if !actor.HasRole("admin", "pegawai") && actor.HasRole("pembimbing_lapangan") {
		var plID, tempatID int
		errPL := h.pool.QueryRow(c.Request.Context(), `SELECT id, id_tempat_program FROM pembimbing_lapangan WHERE id_user = $1`, actor.UserID).Scan(&plID, &tempatID)
		if errPL != nil {
			httpx.WriteError(c, httpx.Forbidden("AKSES_DITOLAK", "anda tidak berhak mengunduh piagam ini"))
			return
		}
		allowed := (plIDTarget != nil && *plIDTarget == plID) || (plIDTarget == nil && tempatIDTarget != nil && *tempatIDTarget == tempatID)
		if !allowed {
			httpx.WriteError(c, httpx.Forbidden("AKSES_DITOLAK", "anda tidak berhak mengunduh piagam ini"))
			return
		}
	}

	if status != PiagamStatusTersedia || fileURL == nil || *fileURL == "" {
		httpx.WriteError(c, httpx.Unprocessable("PIAGAM_BELUM_TERSEDIA", "piagam belum diterbitkan atau berkas belum tersedia"))
		return
	}

	rc, err := h.storage.Open(c.Request.Context(), *fileURL)
	if err != nil {
		httpx.WriteError(c, httpx.NotFound("FILE_TIDAK_DITEMUKAN", "berkas piagam tidak ditemukan di storage"))
		return
	}
	defer rc.Close()

	name := "piagam_guru_pamong.pdf"
	if fileNama != nil && *fileNama != "" {
		name = *fileNama
	}
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%q", name))
	c.Status(http.StatusOK)
	_, _ = io.Copy(c.Writer, rc)
}

// DeletePiagam godoc
// @Summary Hapus Piagam Guru Pamong AM
// @Tags AM - Piagam
// @Security BearerAuth
// @Produce json
// @Param id path int true "ID Piagam AM"
// @Success 200 {object} httpx.SingleResponse{data=map[string]any}
// @Router /admin/am/piagam/{id} [delete]
func (h *PiagamHandler) DeletePiagam(c *gin.Context) {
	id, ok := parsePositiveID(c, "id")
	if !ok {
		return
	}
	var fileURL *string
	err := h.pool.QueryRow(c.Request.Context(), `DELETE FROM piagam_am WHERE id = $1 RETURNING file_url`, id).Scan(&fileURL)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.WriteError(c, httpx.NotFound("PIAGAM_TIDAK_DITEMUKAN", "piagam AM tidak ditemukan"))
		return
	}
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	if fileURL != nil && *fileURL != "" {
		_ = h.storage.Delete(c.Request.Context(), *fileURL)
	}
	httpx.OK(c, gin.H{"deleted_id": id})
}
