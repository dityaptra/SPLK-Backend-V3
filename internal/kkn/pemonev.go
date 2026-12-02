package kkn

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"splk-backend/internal/database"
	"splk-backend/internal/platform/httpx"
)

// PemonevKKN mewakili penugasan dosen pemonev pada kelompok KKN.
type PemonevKKN struct {
	ID            int       `json:"id"`
	IDPeriode     int       `json:"id_periode"`
	IDKelompokKKN int       `json:"id_kelompok_kkn"`
	NamaKelompok  string    `json:"nama_kelompok,omitempty"`
	NamaDesa      string    `json:"nama_desa,omitempty"`
	IDDosen       int       `json:"id_dosen"`
	NamaDosen     string    `json:"nama_dosen,omitempty"`
	NIPDosen      string    `json:"nip_dosen,omitempty"`
	Catatan       *string   `json:"catatan,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
}

type AssignPemonevRequest struct {
	IDPeriode     int     `json:"id_periode" binding:"required"`
	IDKelompokKKN int     `json:"id_kelompok_kkn" binding:"required"`
	IDDosen       int     `json:"id_dosen" binding:"required"`
	Catatan       *string `json:"catatan,omitempty"`
}

// PemonevHandler menangani data dan penugasan dosen Pemonev KKN.
type PemonevHandler struct {
	pool *pgxpool.Pool
}

func NewPemonevHandler(pool *pgxpool.Pool) *PemonevHandler {
	return &PemonevHandler{pool: pool}
}

// ListPemonev godoc
// @Summary Daftar Penugasan Pemonev KKN
// @Tags KKN - Pemonev
// @Security BearerAuth
// @Produce json
// @Param id_periode query int false "Filter ID Periode"
// @Param id_kelompok_kkn query int false "Filter ID Kelompok KKN"
// @Param id_dosen query int false "Filter ID Dosen"
// @Success 200 {object} httpx.SingleResponse{data=[]PemonevKKN}
// @Router /kkn/pemonev [get]
func (h *PemonevHandler) ListPemonev(c *gin.Context) {
	query := `
		SELECT pk.id, pk.id_periode, pk.id_kelompok_kkn, k.nama_kelompok, tp.nama,
		       pk.id_dosen, d.nama, d.nip, pk.catatan, pk.created_at
		FROM pemonev_kkn pk
		JOIN kelompok_kkn k ON pk.id_kelompok_kkn = k.id
		JOIN tempat_program tp ON k.id_tempat_program = tp.id
		JOIN dosen d ON pk.id_dosen = d.id
		WHERE 1=1
	`
	var args []any
	idx := 1
	if v, _ := strconv.Atoi(c.Query("id_periode")); v > 0 {
		query += ` AND pk.id_periode = $` + strconv.Itoa(idx)
		args = append(args, v)
		idx++
	}
	if v, _ := strconv.Atoi(c.Query("id_kelompok_kkn")); v > 0 {
		query += ` AND pk.id_kelompok_kkn = $` + strconv.Itoa(idx)
		args = append(args, v)
		idx++
	}
	if v, _ := strconv.Atoi(c.Query("id_dosen")); v > 0 {
		query += ` AND pk.id_dosen = $` + strconv.Itoa(idx)
		args = append(args, v)
		idx++
	}
	query += ` ORDER BY pk.id DESC`

	rows, err := h.pool.Query(c.Request.Context(), query, args...)
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	defer rows.Close()

	items := []PemonevKKN{}
	for rows.Next() {
		var item PemonevKKN
		if err := rows.Scan(
			&item.ID, &item.IDPeriode, &item.IDKelompokKKN, &item.NamaKelompok, &item.NamaDesa,
			&item.IDDosen, &item.NamaDosen, &item.NIPDosen, &item.Catatan, &item.CreatedAt,
		); err != nil {
			httpx.WriteError(c, err)
			return
		}
		items = append(items, item)
	}
	httpx.OK(c, items)
}

// AssignPemonev godoc
// @Summary Tugaskan Dosen Pemonev KKN
// @Tags KKN - Pemonev
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body AssignPemonevRequest true "Data penugasan pemonev"
// @Success 201 {object} httpx.SingleResponse{data=PemonevKKN}
// @Router /admin/kkn/pemonev [post]
func (h *PemonevHandler) AssignPemonev(c *gin.Context) {
	var req AssignPemonevRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, httpx.BadRequest("VALIDASI_GAGAL", err.Error()))
		return
	}
	var out PemonevKKN
	err := h.pool.QueryRow(c.Request.Context(), `
		INSERT INTO pemonev_kkn (id_periode, id_kelompok_kkn, id_dosen, catatan)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (id_kelompok_kkn, id_dosen) DO UPDATE SET catatan = EXCLUDED.catatan
		RETURNING id, id_periode, id_kelompok_kkn, id_dosen, catatan, created_at
	`, req.IDPeriode, req.IDKelompokKKN, req.IDDosen, req.Catatan).Scan(
		&out.ID, &out.IDPeriode, &out.IDKelompokKKN, &out.IDDosen, &out.Catatan, &out.CreatedAt,
	)
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	httpx.Created(c, out)
}

// DeletePemonev godoc
// @Summary Hapus Penugasan Pemonev KKN
// @Tags KKN - Pemonev
// @Security BearerAuth
// @Produce json
// @Param id path int true "ID Penugasan Pemonev"
// @Success 200 {object} httpx.SingleResponse{data=map[string]string}
// @Router /admin/kkn/pemonev/{id} [delete]
func (h *PemonevHandler) DeletePemonev(c *gin.Context) {
	id, ok := parsePositiveID(c, "id")
	if !ok {
		return
	}
	tag, err := h.pool.Exec(c.Request.Context(), `DELETE FROM pemonev_kkn WHERE id = $1`, id)
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.WriteError(c, httpx.NotFound("PEMONEV_TIDAK_DITEMUKAN", "penugasan pemonev tidak ditemukan"))
		return
	}
	httpx.OK(c, gin.H{"message": "penugasan pemonev berhasil dihapus"})
}
