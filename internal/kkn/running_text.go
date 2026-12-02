package kkn

import (
	"errors"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"splk-backend/internal/database"
	"splk-backend/internal/middleware"
	"splk-backend/internal/platform/httpx"
)

// RunningTextKKN mewakili baris tabel running_text_kkn.
type RunningTextKKN struct {
	ID        int       `json:"id"`
	Teks      string    `json:"teks"`
	IsAktif   bool      `json:"is_aktif"`
	Urutan    int       `json:"urutan"`
	CreatedBy *int      `json:"created_by,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type RunningTextRequest struct {
	Teks    string `json:"teks" binding:"required"`
	IsAktif *bool  `json:"is_aktif,omitempty"`
	Urutan  int    `json:"urutan"`
}

// RunningTextHandler menangani CRUD running text KKN.
type RunningTextHandler struct {
	pool *pgxpool.Pool
}

func NewRunningTextHandler(pool *pgxpool.Pool) *RunningTextHandler {
	return &RunningTextHandler{pool: pool}
}

// ListRunningText godoc
// @Summary Daftar Running Text KKN
// @Tags KKN - Running Text
// @Security BearerAuth
// @Produce json
// @Param aktif_only query bool false "Hanya tampilkan yang aktif"
// @Success 200 {object} httpx.SingleResponse{data=[]RunningTextKKN}
// @Router /kkn/running-text [get]
func (h *RunningTextHandler) ListRunningText(c *gin.Context) {
	query := `SELECT id, teks, is_aktif, urutan, created_by, created_at, updated_at FROM running_text_kkn`
	if c.Query("aktif_only") == "true" {
		query += ` WHERE is_aktif = true`
	}
	query += ` ORDER BY urutan ASC, id DESC`

	rows, err := h.pool.Query(c.Request.Context(), query)
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	defer rows.Close()

	items := []RunningTextKKN{}
	for rows.Next() {
		var rt RunningTextKKN
		if err := rows.Scan(&rt.ID, &rt.Teks, &rt.IsAktif, &rt.Urutan, &rt.CreatedBy, &rt.CreatedAt, &rt.UpdatedAt); err != nil {
			httpx.WriteError(c, err)
			return
		}
		items = append(items, rt)
	}
	httpx.OK(c, items)
}

// CreateRunningText godoc
// @Summary Tambah Running Text KKN
// @Tags KKN - Running Text
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body RunningTextRequest true "Data running text"
// @Success 201 {object} httpx.SingleResponse{data=RunningTextKKN}
// @Router /admin/kkn/running-text [post]
func (h *RunningTextHandler) CreateRunningText(c *gin.Context) {
	actor, _ := middleware.ActorFrom(c)
	var req RunningTextRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, httpx.BadRequest("VALIDASI_GAGAL", err.Error()))
		return
	}
	isAktif := true
	if req.IsAktif != nil {
		isAktif = *req.IsAktif
	}
	var rt RunningTextKKN
	err := h.pool.QueryRow(c.Request.Context(), `
		INSERT INTO running_text_kkn (teks, is_aktif, urutan, created_by)
		VALUES ($1, $2, $3, $4)
		RETURNING id, teks, is_aktif, urutan, created_by, created_at, updated_at
	`, strings.TrimSpace(req.Teks), isAktif, req.Urutan, actor.UserID).Scan(
		&rt.ID, &rt.Teks, &rt.IsAktif, &rt.Urutan, &rt.CreatedBy, &rt.CreatedAt, &rt.UpdatedAt,
	)
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	httpx.Created(c, rt)
}

// UpdateRunningText godoc
// @Summary Ubah Running Text KKN
// @Tags KKN - Running Text
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path int true "ID Running Text"
// @Param request body RunningTextRequest true "Data running text"
// @Success 200 {object} httpx.SingleResponse{data=RunningTextKKN}
// @Router /admin/kkn/running-text/{id} [put]
func (h *RunningTextHandler) UpdateRunningText(c *gin.Context) {
	id, ok := parsePositiveID(c, "id")
	if !ok {
		return
	}
	var req RunningTextRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, httpx.BadRequest("VALIDASI_GAGAL", err.Error()))
		return
	}
	isAktif := true
	if req.IsAktif != nil {
		isAktif = *req.IsAktif
	}
	var rt RunningTextKKN
	err := h.pool.QueryRow(c.Request.Context(), `
		UPDATE running_text_kkn
		SET teks = $1, is_aktif = $2, urutan = $3, updated_at = CURRENT_TIMESTAMP
		WHERE id = $4
		RETURNING id, teks, is_aktif, urutan, created_by, created_at, updated_at
	`, strings.TrimSpace(req.Teks), isAktif, req.Urutan, id).Scan(
		&rt.ID, &rt.Teks, &rt.IsAktif, &rt.Urutan, &rt.CreatedBy, &rt.CreatedAt, &rt.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.WriteError(c, httpx.NotFound("RUNNING_TEXT_TIDAK_DITEMUKAN", "running text tidak ditemukan"))
		return
	}
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	httpx.OK(c, rt)
}

// DeleteRunningText godoc
// @Summary Hapus Running Text KKN
// @Tags KKN - Running Text
// @Security BearerAuth
// @Produce json
// @Param id path int true "ID Running Text"
// @Success 200 {object} httpx.SingleResponse{data=map[string]string}
// @Router /admin/kkn/running-text/{id} [delete]
func (h *RunningTextHandler) DeleteRunningText(c *gin.Context) {
	id, ok := parsePositiveID(c, "id")
	if !ok {
		return
	}
	tag, err := h.pool.Exec(c.Request.Context(), `DELETE FROM running_text_kkn WHERE id = $1`, id)
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.WriteError(c, httpx.NotFound("RUNNING_TEXT_TIDAK_DITEMUKAN", "running text tidak ditemukan"))
		return
	}
	httpx.OK(c, gin.H{"message": "running text berhasil dihapus"})
}
