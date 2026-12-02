package am

import (
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"splk-backend/internal/database"
	"splk-backend/internal/middleware"
	"splk-backend/internal/platform/httpx"
)

// --- 7. Kuota Prodi AM ---

type KuotaProdiAM struct {
	ID              int       `json:"id"`
	IDPeriode       int       `json:"id_periode"`
	IDTempatProgram int       `json:"id_tempat_program"`
	NamaSekolah     string    `json:"nama_sekolah,omitempty"`
	IDProdi         int       `json:"id_prodi"`
	NamaProdi       string    `json:"nama_prodi,omitempty"`
	Kuota           int       `json:"kuota"`
	Terisi          int       `json:"terisi"`
	SisaKuota       int       `json:"sisa_kuota"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type KuotaProdiAMRequest struct {
	IDPeriode       int `json:"id_periode" binding:"required"`
	IDTempatProgram int `json:"id_tempat_program" binding:"required"`
	IDProdi         int `json:"id_prodi" binding:"required"`
	Kuota           int `json:"kuota" binding:"min=0"`
}

// --- 8. Monev AM ---

type MonevAM struct {
	ID                 int       `json:"id"`
	IDPeriode          int       `json:"id_periode"`
	IDPesertaProgram   int       `json:"id_peserta_program"`
	NamaMahasiswa      string    `json:"nama_mahasiswa,omitempty"`
	NIMMahasiswa       string    `json:"nim_mahasiswa,omitempty"`
	IDDosen            int       `json:"id_dosen"`
	NamaDosen          string    `json:"nama_dosen,omitempty"`
	TanggalMonev       string    `json:"tanggal_monev"`
	Catatan            *string   `json:"catatan,omitempty"`
	Skor               *float64  `json:"skor,omitempty"`
	Status             string    `json:"status"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

type MonevAMRequest struct {
	IDPeriode        int      `json:"id_periode" binding:"required"`
	IDPesertaProgram int      `json:"id_peserta_program" binding:"required"`
	IDDosen          int      `json:"id_dosen" binding:"required"`
	TanggalMonev     string   `json:"tanggal_monev" binding:"required"` // YYYY-MM-DD
	Catatan          *string  `json:"catatan,omitempty"`
	Skor             *float64 `json:"skor,omitempty"`
	Status           string   `json:"status,omitempty"` // terjadwal | selesai
}

// KuotaMonevHandler menangani Kuota Prodi AM dan Monev AM.
type KuotaMonevHandler struct {
	pool *pgxpool.Pool
}

func NewKuotaMonevHandler(pool *pgxpool.Pool) *KuotaMonevHandler {
	return &KuotaMonevHandler{pool: pool}
}

// ListKuota godoc
// @Summary Daftar Kuota Prodi AM pada Sekolah Penempatan
// @Tags AM - Kuota Prodi
// @Security BearerAuth
// @Produce json
// @Param id_periode query int false "Filter ID Periode"
// @Param id_tempat_program query int false "Filter ID Sekolah"
// @Param id_prodi query int false "Filter ID Prodi"
// @Success 200 {object} httpx.SingleResponse{data=[]KuotaProdiAM}
// @Router /am/kuota-prodi [get]
func (h *KuotaMonevHandler) ListKuota(c *gin.Context) {
	query := `
		SELECT kp.id, kp.id_periode, kp.id_tempat_program, tp.nama, kp.id_prodi, ps.nama,
		       kp.kuota,
		       COALESCE((
		           SELECT COUNT(*)
		           FROM peserta_program pp
		           JOIN mahasiswa m ON pp.id_mahasiswa = m.id
		           WHERE pp.id_periode = kp.id_periode
		             AND pp.id_tempat_program = kp.id_tempat_program
		             AND m.id_prodi = kp.id_prodi
		             AND pp.status != 'ditolak'
		       ), 0) AS terisi,
		       kp.updated_at
		FROM kuota_prodi_am kp
		JOIN tempat_program tp ON kp.id_tempat_program = tp.id
		JOIN program_studi ps ON kp.id_prodi = ps.id
		WHERE 1=1
	`
	var args []any
	idx := 1
	if v, _ := strconv.Atoi(c.Query("id_periode")); v > 0 {
		query += ` AND kp.id_periode = $` + strconv.Itoa(idx)
		args = append(args, v)
		idx++
	}
	if v, _ := strconv.Atoi(c.Query("id_tempat_program")); v > 0 {
		query += ` AND kp.id_tempat_program = $` + strconv.Itoa(idx)
		args = append(args, v)
		idx++
	}
	if v, _ := strconv.Atoi(c.Query("id_prodi")); v > 0 {
		query += ` AND kp.id_prodi = $` + strconv.Itoa(idx)
		args = append(args, v)
		idx++
	}
	query += ` ORDER BY tp.nama ASC, ps.nama ASC`

	rows, err := h.pool.Query(c.Request.Context(), query, args...)
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	defer rows.Close()

	items := []KuotaProdiAM{}
	for rows.Next() {
		var k KuotaProdiAM
		if err := rows.Scan(&k.ID, &k.IDPeriode, &k.IDTempatProgram, &k.NamaSekolah, &k.IDProdi, &k.NamaProdi, &k.Kuota, &k.Terisi, &k.UpdatedAt); err != nil {
			httpx.WriteError(c, err)
			return
		}
		k.SisaKuota = k.Kuota - k.Terisi
		if k.SisaKuota < 0 {
			k.SisaKuota = 0
		}
		items = append(items, k)
	}
	httpx.OK(c, items)
}

// UpsertKuota godoc
// @Summary Atur/Simpan Kuota Prodi AM
// @Tags AM - Kuota Prodi
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body KuotaProdiAMRequest true "Data kuota prodi AM"
// @Success 200 {object} httpx.SingleResponse{data=KuotaProdiAM}
// @Router /admin/am/kuota-prodi [post]
func (h *KuotaMonevHandler) UpsertKuota(c *gin.Context) {
	var req KuotaProdiAMRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, httpx.BadRequest("VALIDASI_GAGAL", err.Error()))
		return
	}
	var out KuotaProdiAM
	err := h.pool.QueryRow(c.Request.Context(), `
		INSERT INTO kuota_prodi_am (id_periode, id_tempat_program, id_prodi, kuota)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (id_periode, id_tempat_program, id_prodi) DO UPDATE SET
			kuota = EXCLUDED.kuota,
			updated_at = CURRENT_TIMESTAMP
		RETURNING id, id_periode, id_tempat_program, id_prodi, kuota, updated_at
	`, req.IDPeriode, req.IDTempatProgram, req.IDProdi, req.Kuota).Scan(
		&out.ID, &out.IDPeriode, &out.IDTempatProgram, &out.IDProdi, &out.Kuota, &out.UpdatedAt,
	)
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	out.SisaKuota = out.Kuota
	httpx.OK(c, out)
}

// DeleteKuota godoc
// @Summary Hapus Kuota Prodi AM
// @Tags AM - Kuota Prodi
// @Security BearerAuth
// @Produce json
// @Param id path int true "ID Kuota Prodi AM"
// @Success 200 {object} httpx.SingleResponse{data=map[string]string}
// @Router /admin/am/kuota-prodi/{id} [delete]
func (h *KuotaMonevHandler) DeleteKuota(c *gin.Context) {
	id, ok := parsePositiveID(c, "id")
	if !ok {
		return
	}
	tag, err := h.pool.Exec(c.Request.Context(), `DELETE FROM kuota_prodi_am WHERE id = $1`, id)
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.WriteError(c, httpx.NotFound("KUOTA_TIDAK_DITEMUKAN", "kuota prodi AM tidak ditemukan"))
		return
	}
	httpx.OK(c, gin.H{"message": "kuota prodi AM berhasil dihapus"})
}

// ListMonev godoc
// @Summary Daftar Monitoring dan Evaluasi (Monev) AM
// @Tags AM - Monev
// @Security BearerAuth
// @Produce json
// @Param id_periode query int false "Filter ID Periode"
// @Param id_peserta_program query int false "Filter ID Peserta Program"
// @Param id_dosen query int false "Filter ID Dosen"
// @Success 200 {object} httpx.SingleResponse{data=[]MonevAM}
// @Router /am/monev [get]
func (h *KuotaMonevHandler) ListMonev(c *gin.Context) {
	query := `
		SELECT mv.id, mv.id_periode, mv.id_peserta_program, m.nama, m.nim,
		       mv.id_dosen, d.nama, TO_CHAR(mv.tanggal_monev, 'YYYY-MM-DD'),
		       mv.catatan, mv.skor, mv.status, mv.created_at, mv.updated_at
		FROM monev_am mv
		JOIN peserta_program pp ON mv.id_peserta_program = pp.id
		JOIN mahasiswa m ON pp.id_mahasiswa = m.id
		JOIN dosen d ON mv.id_dosen = d.id
		WHERE 1=1
	`
	var args []any
	idx := 1
	if v, _ := strconv.Atoi(c.Query("id_periode")); v > 0 {
		query += ` AND mv.id_periode = $` + strconv.Itoa(idx)
		args = append(args, v)
		idx++
	}
	if v, _ := strconv.Atoi(c.Query("id_peserta_program")); v > 0 {
		query += ` AND mv.id_peserta_program = $` + strconv.Itoa(idx)
		args = append(args, v)
		idx++
	}
	if v, _ := strconv.Atoi(c.Query("id_dosen")); v > 0 {
		query += ` AND mv.id_dosen = $` + strconv.Itoa(idx)
		args = append(args, v)
		idx++
	}
	query += ` ORDER BY mv.tanggal_monev DESC, mv.id DESC`

	rows, err := h.pool.Query(c.Request.Context(), query, args...)
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	defer rows.Close()

	items := []MonevAM{}
	for rows.Next() {
		var mv MonevAM
		if err := rows.Scan(
			&mv.ID, &mv.IDPeriode, &mv.IDPesertaProgram, &mv.NamaMahasiswa, &mv.NIMMahasiswa,
			&mv.IDDosen, &mv.NamaDosen, &mv.TanggalMonev, &mv.Catatan, &mv.Skor, &mv.Status,
			&mv.CreatedAt, &mv.UpdatedAt,
		); err != nil {
			httpx.WriteError(c, err)
			return
		}
		items = append(items, mv)
	}
	httpx.OK(c, items)
}

// CreateMonev godoc
// @Summary Tambah Monev AM (Admin/PIC/Dosen)
// @Tags AM - Monev
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body MonevAMRequest true "Data monev AM"
// @Success 201 {object} httpx.SingleResponse{data=MonevAM}
// @Router /am/monev [post]
func (h *KuotaMonevHandler) CreateMonev(c *gin.Context) {
	actor, _ := middleware.ActorFrom(c)
	if !actor.HasRole("admin", "pegawai", "dosen") {
		httpx.WriteError(c, httpx.Forbidden("AKSES_DITOLAK", "hanya admin, PIC/pegawai, atau dosen yang dapat mencatat monev AM"))
		return
	}
	var req MonevAMRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, httpx.BadRequest("VALIDASI_GAGAL", err.Error()))
		return
	}
	if _, err := time.Parse("2006-01-02", req.TanggalMonev); err != nil {
		httpx.WriteError(c, httpx.Unprocessable("FORMAT_TANGGAL_TIDAK_VALID", "format tanggal_monev harus YYYY-MM-DD"))
		return
	}
	status := strings.TrimSpace(req.Status)
	if status == "" {
		status = "terjadwal"
	}
	var out MonevAM
	err := h.pool.QueryRow(c.Request.Context(), `
		INSERT INTO monev_am (id_periode, id_peserta_program, id_dosen, tanggal_monev, catatan, skor, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, id_periode, id_peserta_program, id_dosen, TO_CHAR(tanggal_monev, 'YYYY-MM-DD'), catatan, skor, status, created_at, updated_at
	`, req.IDPeriode, req.IDPesertaProgram, req.IDDosen, req.TanggalMonev, req.Catatan, req.Skor, status).Scan(
		&out.ID, &out.IDPeriode, &out.IDPesertaProgram, &out.IDDosen, &out.TanggalMonev,
		&out.Catatan, &out.Skor, &out.Status, &out.CreatedAt, &out.UpdatedAt,
	)
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	httpx.Created(c, out)
}

// UpdateMonev godoc
// @Summary Ubah Monev AM (Admin/PIC/Dosen)
// @Tags AM - Monev
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path int true "ID Monev AM"
// @Param request body MonevAMRequest true "Data monev AM"
// @Success 200 {object} httpx.SingleResponse{data=MonevAM}
// @Router /am/monev/{id} [put]
func (h *KuotaMonevHandler) UpdateMonev(c *gin.Context) {
	actor, _ := middleware.ActorFrom(c)
	if !actor.HasRole("admin", "pegawai", "dosen") {
		httpx.WriteError(c, httpx.Forbidden("AKSES_DITOLAK", "hanya admin, PIC/pegawai, atau dosen yang dapat mengubah monev AM"))
		return
	}
	id, ok := parsePositiveID(c, "id")
	if !ok {
		return
	}
	var req MonevAMRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, httpx.BadRequest("VALIDASI_GAGAL", err.Error()))
		return
	}
	if _, err := time.Parse("2006-01-02", req.TanggalMonev); err != nil {
		httpx.WriteError(c, httpx.Unprocessable("FORMAT_TANGGAL_TIDAK_VALID", "format tanggal_monev harus YYYY-MM-DD"))
		return
	}
	status := strings.TrimSpace(req.Status)
	if status == "" {
		status = "selesai"
	}
	var out MonevAM
	err := h.pool.QueryRow(c.Request.Context(), `
		UPDATE monev_am
		SET id_periode = $1, id_peserta_program = $2, id_dosen = $3, tanggal_monev = $4,
		    catatan = $5, skor = $6, status = $7, updated_at = CURRENT_TIMESTAMP
		WHERE id = $8
		RETURNING id, id_periode, id_peserta_program, id_dosen, TO_CHAR(tanggal_monev, 'YYYY-MM-DD'), catatan, skor, status, created_at, updated_at
	`, req.IDPeriode, req.IDPesertaProgram, req.IDDosen, req.TanggalMonev, req.Catatan, req.Skor, status, id).Scan(
		&out.ID, &out.IDPeriode, &out.IDPesertaProgram, &out.IDDosen, &out.TanggalMonev,
		&out.Catatan, &out.Skor, &out.Status, &out.CreatedAt, &out.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.WriteError(c, httpx.NotFound("MONEV_TIDAK_DITEMUKAN", "data monev AM tidak ditemukan"))
		return
	}
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	httpx.OK(c, out)
}

// DeleteMonev godoc
// @Summary Hapus Monev AM
// @Tags AM - Monev
// @Security BearerAuth
// @Produce json
// @Param id path int true "ID Monev AM"
// @Success 200 {object} httpx.SingleResponse{data=map[string]string}
// @Router /am/monev/{id} [delete]
func (h *KuotaMonevHandler) DeleteMonev(c *gin.Context) {
	actor, _ := middleware.ActorFrom(c)
	if !actor.HasRole("admin", "pegawai") {
		httpx.WriteError(c, httpx.Forbidden("AKSES_DITOLAK", "hanya admin atau PIC/pegawai yang dapat menghapus monev AM"))
		return
	}
	id, ok := parsePositiveID(c, "id")
	if !ok {
		return
	}
	tag, err := h.pool.Exec(c.Request.Context(), `DELETE FROM monev_am WHERE id = $1`, id)
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.WriteError(c, httpx.NotFound("MONEV_TIDAK_DITEMUKAN", "data monev AM tidak ditemukan"))
		return
	}
	httpx.OK(c, gin.H{"message": "data monev AM berhasil dihapus"})
}
