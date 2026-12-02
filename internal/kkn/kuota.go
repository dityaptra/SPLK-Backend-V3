package kkn

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"splk-backend/internal/database"
	"splk-backend/internal/platform/httpx"
)

// KuotaProdiKKN mewakili pengaturan kuota Prodi pada lokasi desa KKN.
type KuotaProdiKKN struct {
	ID              int       `json:"id"`
	IDPeriode       int       `json:"id_periode"`
	IDTempatProgram int       `json:"id_tempat_program"`
	NamaDesa        string    `json:"nama_desa,omitempty"`
	IDProdi         int       `json:"id_prodi"`
	NamaProdi       string    `json:"nama_prodi,omitempty"`
	Kuota           int       `json:"kuota"`
	Terisi          int       `json:"terisi"`
	SisaKuota       int       `json:"sisa_kuota"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type KuotaProdiRequest struct {
	IDPeriode       int `json:"id_periode" binding:"required"`
	IDTempatProgram int `json:"id_tempat_program" binding:"required"`
	IDProdi         int `json:"id_prodi" binding:"required"`
	Kuota           int `json:"kuota" binding:"min=0"`
}

// KuotaHandler menangani CRUD kuota Prodi pada lokasi desa KKN.
type KuotaHandler struct {
	pool *pgxpool.Pool
}

func NewKuotaHandler(pool *pgxpool.Pool) *KuotaHandler {
	return &KuotaHandler{pool: pool}
}

// ListKuota godoc
// @Summary Daftar Kuota Prodi KKN
// @Tags KKN - Kuota Prodi
// @Security BearerAuth
// @Produce json
// @Param id_periode query int false "Filter ID Periode"
// @Param id_tempat_program query int false "Filter ID Desa/Tempat Program"
// @Param id_prodi query int false "Filter ID Prodi"
// @Success 200 {object} httpx.SingleResponse{data=[]KuotaProdiKKN}
// @Router /kkn/kuota-prodi [get]
func (h *KuotaHandler) ListKuota(c *gin.Context) {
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
		FROM kuota_prodi_kkn kp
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

	items := []KuotaProdiKKN{}
	for rows.Next() {
		var k KuotaProdiKKN
		if err := rows.Scan(
			&k.ID, &k.IDPeriode, &k.IDTempatProgram, &k.NamaDesa, &k.IDProdi, &k.NamaProdi,
			&k.Kuota, &k.Terisi, &k.UpdatedAt,
		); err != nil {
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
// @Summary Atur/Simpan Kuota Prodi KKN
// @Tags KKN - Kuota Prodi
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body KuotaProdiRequest true "Data kuota prodi KKN"
// @Success 200 {object} httpx.SingleResponse{data=KuotaProdiKKN}
// @Router /admin/kkn/kuota-prodi [post]
func (h *KuotaHandler) UpsertKuota(c *gin.Context) {
	var req KuotaProdiRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, httpx.BadRequest("VALIDASI_GAGAL", err.Error()))
		return
	}
	var out KuotaProdiKKN
	err := h.pool.QueryRow(c.Request.Context(), `
		INSERT INTO kuota_prodi_kkn (id_periode, id_tempat_program, id_prodi, kuota)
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
// @Summary Hapus Kuota Prodi KKN
// @Tags KKN - Kuota Prodi
// @Security BearerAuth
// @Produce json
// @Param id path int true "ID Kuota Prodi"
// @Success 200 {object} httpx.SingleResponse{data=map[string]string}
// @Router /admin/kkn/kuota-prodi/{id} [delete]
func (h *KuotaHandler) DeleteKuota(c *gin.Context) {
	id, ok := parsePositiveID(c, "id")
	if !ok {
		return
	}
	tag, err := h.pool.Exec(c.Request.Context(), `DELETE FROM kuota_prodi_kkn WHERE id = $1`, id)
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.WriteError(c, httpx.NotFound("KUOTA_TIDAK_DITEMUKAN", "kuota prodi KKN tidak ditemukan"))
		return
	}
	httpx.OK(c, gin.H{"message": "kuota prodi KKN berhasil dihapus"})
}
