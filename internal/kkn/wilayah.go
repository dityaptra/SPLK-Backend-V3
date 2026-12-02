package kkn

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"splk-backend/internal/database"
	"splk-backend/internal/platform/httpx"
)

// Kabupaten mewakili baris tabel kabupaten.
type Kabupaten struct {
	ID   int     `json:"id"`
	Nama string  `json:"nama"`
	Kode *string `json:"kode,omitempty"`
}

// Kecamatan mewakili baris tabel kecamatan.
type Kecamatan struct {
	ID            int     `json:"id"`
	IDKabupaten   int     `json:"id_kabupaten"`
	NamaKabupaten string  `json:"nama_kabupaten,omitempty"`
	Nama          string  `json:"nama"`
	Kode          *string `json:"kode,omitempty"`
}

// Desa mewakili baris tabel desa.
type Desa struct {
	ID            int     `json:"id"`
	IDKecamatan   int     `json:"id_kecamatan"`
	NamaKecamatan string  `json:"nama_kecamatan,omitempty"`
	IDKabupaten   int     `json:"id_kabupaten,omitempty"`
	NamaKabupaten string  `json:"nama_kabupaten,omitempty"`
	Nama          string  `json:"nama"`
	Kode          *string `json:"kode,omitempty"`
}

type KabupatenRequest struct {
	Nama string  `json:"nama" binding:"required,max=100"`
	Kode *string `json:"kode,omitempty" binding:"omitempty,max=20"`
}

type KecamatanRequest struct {
	IDKabupaten int     `json:"id_kabupaten" binding:"required"`
	Nama        string  `json:"nama" binding:"required,max=100"`
	Kode        *string `json:"kode,omitempty" binding:"omitempty,max=20"`
}

type DesaRequest struct {
	IDKecamatan int     `json:"id_kecamatan" binding:"required"`
	Nama        string  `json:"nama" binding:"required,max=100"`
	Kode        *string `json:"kode,omitempty" binding:"omitempty,max=20"`
}

// WilayahHandler menangani CRUD Master Wilayah KKN (Kabupaten, Kecamatan, Desa).
type WilayahHandler struct {
	pool *pgxpool.Pool
}

func NewWilayahHandler(pool *pgxpool.Pool) *WilayahHandler {
	return &WilayahHandler{pool: pool}
}

func parsePositiveID(c *gin.Context, param string) (int, bool) {
	id, err := strconv.Atoi(c.Param(param))
	if err != nil || id <= 0 {
		httpx.WriteError(c, httpx.BadRequest("ID_TIDAK_VALID", "parameter id harus berupa angka positif"))
		return 0, false
	}
	return id, true
}

// ListKabupaten godoc
// @Summary Daftar Kabupaten KKN
// @Tags KKN - Wilayah
// @Security BearerAuth
// @Produce json
// @Success 200 {object} httpx.SingleResponse{data=[]Kabupaten}
// @Router /kkn/wilayah/kabupaten [get]
func (h *WilayahHandler) ListKabupaten(c *gin.Context) {
	rows, err := h.pool.Query(c.Request.Context(), `SELECT id, nama, kode FROM kabupaten ORDER BY nama ASC`)
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	defer rows.Close()
	items := []Kabupaten{}
	for rows.Next() {
		var k Kabupaten
		if err := rows.Scan(&k.ID, &k.Nama, &k.Kode); err != nil {
			httpx.WriteError(c, err)
			return
		}
		items = append(items, k)
	}
	httpx.OK(c, items)
}

// CreateKabupaten godoc
// @Summary Tambah Kabupaten KKN
// @Tags KKN - Wilayah
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body KabupatenRequest true "Data kabupaten"
// @Success 201 {object} httpx.SingleResponse{data=Kabupaten}
// @Router /admin/kkn/wilayah/kabupaten [post]
func (h *WilayahHandler) CreateKabupaten(c *gin.Context) {
	var req KabupatenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, httpx.BadRequest("VALIDASI_GAGAL", err.Error()))
		return
	}
	var out Kabupaten
	err := h.pool.QueryRow(c.Request.Context(),
		`INSERT INTO kabupaten (nama, kode) VALUES ($1, $2) RETURNING id, nama, kode`,
		strings.TrimSpace(req.Nama), req.Kode,
	).Scan(&out.ID, &out.Nama, &out.Kode)
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	httpx.Created(c, out)
}

// UpdateKabupaten godoc
// @Summary Ubah Kabupaten KKN
// @Tags KKN - Wilayah
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path int true "ID Kabupaten"
// @Param request body KabupatenRequest true "Data kabupaten"
// @Success 200 {object} httpx.SingleResponse{data=Kabupaten}
// @Router /admin/kkn/wilayah/kabupaten/{id} [put]
func (h *WilayahHandler) UpdateKabupaten(c *gin.Context) {
	id, ok := parsePositiveID(c, "id")
	if !ok {
		return
	}
	var req KabupatenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, httpx.BadRequest("VALIDASI_GAGAL", err.Error()))
		return
	}
	var out Kabupaten
	err := h.pool.QueryRow(c.Request.Context(),
		`UPDATE kabupaten SET nama = $1, kode = $2 WHERE id = $3 RETURNING id, nama, kode`,
		strings.TrimSpace(req.Nama), req.Kode, id,
	).Scan(&out.ID, &out.Nama, &out.Kode)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.WriteError(c, httpx.NotFound("KABUPATEN_TIDAK_DITEMUKAN", "kabupaten tidak ditemukan"))
		return
	}
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	httpx.OK(c, out)
}

// DeleteKabupaten godoc
// @Summary Hapus Kabupaten KKN
// @Tags KKN - Wilayah
// @Security BearerAuth
// @Produce json
// @Param id path int true "ID Kabupaten"
// @Success 200 {object} httpx.SingleResponse{data=map[string]string}
// @Router /admin/kkn/wilayah/kabupaten/{id} [delete]
func (h *WilayahHandler) DeleteKabupaten(c *gin.Context) {
	id, ok := parsePositiveID(c, "id")
	if !ok {
		return
	}
	tag, err := h.pool.Exec(c.Request.Context(), `DELETE FROM kabupaten WHERE id = $1`, id)
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.WriteError(c, httpx.NotFound("KABUPATEN_TIDAK_DITEMUKAN", "kabupaten tidak ditemukan"))
		return
	}
	httpx.OK(c, gin.H{"message": "kabupaten berhasil dihapus"})
}

// ListKecamatan godoc
// @Summary Daftar Kecamatan KKN
// @Tags KKN - Wilayah
// @Security BearerAuth
// @Produce json
// @Param id_kabupaten query int false "Filter ID Kabupaten"
// @Success 200 {object} httpx.SingleResponse{data=[]Kecamatan}
// @Router /kkn/wilayah/kecamatan [get]
func (h *WilayahHandler) ListKecamatan(c *gin.Context) {
	kabID, _ := strconv.Atoi(c.Query("id_kabupaten"))
	query := `
		SELECT kc.id, kc.id_kabupaten, kb.nama, kc.nama, kc.kode
		FROM kecamatan kc
		JOIN kabupaten kb ON kc.id_kabupaten = kb.id
	`
	var args []any
	if kabID > 0 {
		query += ` WHERE kc.id_kabupaten = $1`
		args = append(args, kabID)
	}
	query += ` ORDER BY kc.nama ASC`
	rows, err := h.pool.Query(c.Request.Context(), query, args...)
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	defer rows.Close()
	items := []Kecamatan{}
	for rows.Next() {
		var k Kecamatan
		if err := rows.Scan(&k.ID, &k.IDKabupaten, &k.NamaKabupaten, &k.Nama, &k.Kode); err != nil {
			httpx.WriteError(c, err)
			return
		}
		items = append(items, k)
	}
	httpx.OK(c, items)
}

// CreateKecamatan godoc
// @Summary Tambah Kecamatan KKN
// @Tags KKN - Wilayah
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body KecamatanRequest true "Data kecamatan"
// @Success 201 {object} httpx.SingleResponse{data=Kecamatan}
// @Router /admin/kkn/wilayah/kecamatan [post]
func (h *WilayahHandler) CreateKecamatan(c *gin.Context) {
	var req KecamatanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, httpx.BadRequest("VALIDASI_GAGAL", err.Error()))
		return
	}
	var out Kecamatan
	err := h.pool.QueryRow(c.Request.Context(),
		`INSERT INTO kecamatan (id_kabupaten, nama, kode) VALUES ($1, $2, $3) RETURNING id, id_kabupaten, nama, kode`,
		req.IDKabupaten, strings.TrimSpace(req.Nama), req.Kode,
	).Scan(&out.ID, &out.IDKabupaten, &out.Nama, &out.Kode)
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	httpx.Created(c, out)
}

// UpdateKecamatan godoc
// @Summary Ubah Kecamatan KKN
// @Tags KKN - Wilayah
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path int true "ID Kecamatan"
// @Param request body KecamatanRequest true "Data kecamatan"
// @Success 200 {object} httpx.SingleResponse{data=Kecamatan}
// @Router /admin/kkn/wilayah/kecamatan/{id} [put]
func (h *WilayahHandler) UpdateKecamatan(c *gin.Context) {
	id, ok := parsePositiveID(c, "id")
	if !ok {
		return
	}
	var req KecamatanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, httpx.BadRequest("VALIDASI_GAGAL", err.Error()))
		return
	}
	var out Kecamatan
	err := h.pool.QueryRow(c.Request.Context(),
		`UPDATE kecamatan SET id_kabupaten = $1, nama = $2, kode = $3 WHERE id = $4 RETURNING id, id_kabupaten, nama, kode`,
		req.IDKabupaten, strings.TrimSpace(req.Nama), req.Kode, id,
	).Scan(&out.ID, &out.IDKabupaten, &out.Nama, &out.Kode)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.WriteError(c, httpx.NotFound("KECAMATAN_TIDAK_DITEMUKAN", "kecamatan tidak ditemukan"))
		return
	}
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	httpx.OK(c, out)
}

// DeleteKecamatan godoc
// @Summary Hapus Kecamatan KKN
// @Tags KKN - Wilayah
// @Security BearerAuth
// @Produce json
// @Param id path int true "ID Kecamatan"
// @Success 200 {object} httpx.SingleResponse{data=map[string]string}
// @Router /admin/kkn/wilayah/kecamatan/{id} [delete]
func (h *WilayahHandler) DeleteKecamatan(c *gin.Context) {
	id, ok := parsePositiveID(c, "id")
	if !ok {
		return
	}
	tag, err := h.pool.Exec(c.Request.Context(), `DELETE FROM kecamatan WHERE id = $1`, id)
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.WriteError(c, httpx.NotFound("KECAMATAN_TIDAK_DITEMUKAN", "kecamatan tidak ditemukan"))
		return
	}
	httpx.OK(c, gin.H{"message": "kecamatan berhasil dihapus"})
}

// ListDesa godoc
// @Summary Daftar Desa/Kelurahan KKN
// @Tags KKN - Wilayah
// @Security BearerAuth
// @Produce json
// @Param id_kecamatan query int false "Filter ID Kecamatan"
// @Success 200 {object} httpx.SingleResponse{data=[]Desa}
// @Router /kkn/wilayah/desa [get]
func (h *WilayahHandler) ListDesa(c *gin.Context) {
	kecID, _ := strconv.Atoi(c.Query("id_kecamatan"))
	query := `
		SELECT d.id, d.id_kecamatan, kc.nama, kc.id_kabupaten, kb.nama, d.nama, d.kode
		FROM desa d
		JOIN kecamatan kc ON d.id_kecamatan = kc.id
		JOIN kabupaten kb ON kc.id_kabupaten = kb.id
	`
	var args []any
	if kecID > 0 {
		query += ` WHERE d.id_kecamatan = $1`
		args = append(args, kecID)
	}
	query += ` ORDER BY d.nama ASC`
	rows, err := h.pool.Query(c.Request.Context(), query, args...)
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	defer rows.Close()
	items := []Desa{}
	for rows.Next() {
		var d Desa
		if err := rows.Scan(&d.ID, &d.IDKecamatan, &d.NamaKecamatan, &d.IDKabupaten, &d.NamaKabupaten, &d.Nama, &d.Kode); err != nil {
			httpx.WriteError(c, err)
			return
		}
		items = append(items, d)
	}
	httpx.OK(c, items)
}

// CreateDesa godoc
// @Summary Tambah Desa/Kelurahan KKN
// @Tags KKN - Wilayah
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body DesaRequest true "Data desa"
// @Success 201 {object} httpx.SingleResponse{data=Desa}
// @Router /admin/kkn/wilayah/desa [post]
func (h *WilayahHandler) CreateDesa(c *gin.Context) {
	var req DesaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, httpx.BadRequest("VALIDASI_GAGAL", err.Error()))
		return
	}
	var out Desa
	err := h.pool.QueryRow(c.Request.Context(),
		`INSERT INTO desa (id_kecamatan, nama, kode) VALUES ($1, $2, $3) RETURNING id, id_kecamatan, nama, kode`,
		req.IDKecamatan, strings.TrimSpace(req.Nama), req.Kode,
	).Scan(&out.ID, &out.IDKecamatan, &out.Nama, &out.Kode)
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	httpx.Created(c, out)
}

// UpdateDesa godoc
// @Summary Ubah Desa/Kelurahan KKN
// @Tags KKN - Wilayah
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path int true "ID Desa"
// @Param request body DesaRequest true "Data desa"
// @Success 200 {object} httpx.SingleResponse{data=Desa}
// @Router /admin/kkn/wilayah/desa/{id} [put]
func (h *WilayahHandler) UpdateDesa(c *gin.Context) {
	id, ok := parsePositiveID(c, "id")
	if !ok {
		return
	}
	var req DesaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, httpx.BadRequest("VALIDASI_GAGAL", err.Error()))
		return
	}
	var out Desa
	err := h.pool.QueryRow(c.Request.Context(),
		`UPDATE desa SET id_kecamatan = $1, nama = $2, kode = $3 WHERE id = $4 RETURNING id, id_kecamatan, nama, kode`,
		req.IDKecamatan, strings.TrimSpace(req.Nama), req.Kode, id,
	).Scan(&out.ID, &out.IDKecamatan, &out.Nama, &out.Kode)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.WriteError(c, httpx.NotFound("DESA_TIDAK_DITEMUKAN", "desa tidak ditemukan"))
		return
	}
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	httpx.OK(c, out)
}

// DeleteDesa godoc
// @Summary Hapus Desa/Kelurahan KKN
// @Tags KKN - Wilayah
// @Security BearerAuth
// @Produce json
// @Param id path int true "ID Desa"
// @Success 200 {object} httpx.SingleResponse{data=map[string]string}
// @Router /admin/kkn/wilayah/desa/{id} [delete]
func (h *WilayahHandler) DeleteDesa(c *gin.Context) {
	id, ok := parsePositiveID(c, "id")
	if !ok {
		return
	}
	tag, err := h.pool.Exec(c.Request.Context(), `DELETE FROM desa WHERE id = $1`, id)
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.WriteError(c, httpx.NotFound("DESA_TIDAK_DITEMUKAN", "desa tidak ditemukan"))
		return
	}
	httpx.OK(c, gin.H{"message": "desa berhasil dihapus"})
}

// Ensure context import is used when extending
var _ = context.Background
