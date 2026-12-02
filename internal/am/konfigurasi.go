// Package am mengelola fitur Asistensi Mengajar (AM): flag jenis, pengaturan jurnal/proker,
// jenis & prasyarat berkas, kuota prodi sekolah, monev, vicon, ruang kolaboratif, dan dokumen instrumen.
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

func parsePositiveID(c *gin.Context, param string) (int, bool) {
	id, err := strconv.Atoi(c.Param(param))
	if err != nil || id <= 0 {
		httpx.WriteError(c, httpx.BadRequest("ID_TIDAK_VALID", "parameter id harus berupa angka positif"))
		return 0, false
	}
	return id, true
}

// --- 1. Flag Jenis AM ---

type FlagJenisAM struct {
	ID         int       `json:"id"`
	Jenis      string    `json:"jenis"`
	Flag       string    `json:"flag"`
	Keterangan *string   `json:"keterangan,omitempty"`
	IsAktif    bool      `json:"is_aktif"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type FlagJenisRequest struct {
	Jenis      string  `json:"jenis" binding:"required,max=100"`
	Flag       string  `json:"flag" binding:"required,max=50"`
	Keterangan *string `json:"keterangan,omitempty"`
	IsAktif    *bool   `json:"is_aktif,omitempty"`
}

// --- 2 & 3. Pengaturan Jurnal & Proker AM ---

type PengaturanAM struct {
	ID              int       `json:"id"`
	IDPeriode       *int      `json:"id_periode,omitempty"`
	KetentuanJurnal string    `json:"ketentuan_jurnal"`
	BatasJurnal     string    `json:"batas_jurnal"`
	KetentuanProker string    `json:"ketentuan_proker"`
	IsAktif         bool      `json:"is_aktif"`
	UpdatedBy       *int      `json:"updated_by,omitempty"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type PengaturanAMRequest struct {
	IDPeriode       *int   `json:"id_periode,omitempty"`
	KetentuanJurnal string `json:"ketentuan_jurnal"`
	BatasJurnal     string `json:"batas_jurnal"`
	KetentuanProker string `json:"ketentuan_proker"`
	IsAktif         *bool  `json:"is_aktif,omitempty"`
}

// --- 6. Jenis Berkas AM ---

type JenisBerkasAM struct {
	ID         int       `json:"id"`
	Kode       string    `json:"kode"`
	Nama       string    `json:"nama"`
	Keterangan *string   `json:"keterangan,omitempty"`
	IsAktif    bool      `json:"is_aktif"`
	CreatedAt  time.Time `json:"created_at"`
}

type JenisBerkasRequest struct {
	Kode       string  `json:"kode" binding:"required,max=50"`
	Nama       string  `json:"nama" binding:"required,max=120"`
	Keterangan *string `json:"keterangan,omitempty"`
	IsAktif    *bool   `json:"is_aktif,omitempty"`
}

// --- 4. Prasyarat Berkas AM ---

type PrasyaratBerkasAM struct {
	ID             int       `json:"id"`
	IDPeriode      *int      `json:"id_periode,omitempty"`
	IDJenisBerkas  int       `json:"id_jenis_berkas"`
	KodeBerkas     string    `json:"kode_berkas,omitempty"`
	NamaBerkas     string    `json:"nama_berkas,omitempty"`
	Wajib          bool      `json:"wajib"`
	Keterangan     *string   `json:"keterangan,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

type PrasyaratBerkasRequest struct {
	IDPeriode     *int    `json:"id_periode,omitempty"`
	IDJenisBerkas int     `json:"id_jenis_berkas" binding:"required"`
	Wajib         *bool   `json:"wajib,omitempty"`
	Keterangan    *string `json:"keterangan,omitempty"`
}

// KonfigurasiHandler menangani Flag Jenis AM, Pengaturan Jurnal/Proker AM, Jenis Berkas AM, dan Prasyarat Berkas AM.
type KonfigurasiHandler struct {
	pool *pgxpool.Pool
}

func NewKonfigurasiHandler(pool *pgxpool.Pool) *KonfigurasiHandler {
	return &KonfigurasiHandler{pool: pool}
}

// ListFlagJenis godoc
// @Summary Daftar Flag Jenis AM
// @Tags AM - Konfigurasi
// @Security BearerAuth
// @Produce json
// @Success 200 {object} httpx.SingleResponse{data=[]FlagJenisAM}
// @Router /am/flag-jenis [get]
func (h *KonfigurasiHandler) ListFlagJenis(c *gin.Context) {
	rows, err := h.pool.Query(c.Request.Context(), `
		SELECT id, jenis, flag, keterangan, is_aktif, created_at, updated_at
		FROM flag_jenis_am ORDER BY id ASC
	`)
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	defer rows.Close()
	items := []FlagJenisAM{}
	for rows.Next() {
		var it FlagJenisAM
		if err := rows.Scan(&it.ID, &it.Jenis, &it.Flag, &it.Keterangan, &it.IsAktif, &it.CreatedAt, &it.UpdatedAt); err != nil {
			httpx.WriteError(c, err)
			return
		}
		items = append(items, it)
	}
	httpx.OK(c, items)
}

// CreateFlagJenis godoc
// @Summary Tambah Flag Jenis AM
// @Tags AM - Konfigurasi
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body FlagJenisRequest true "Data flag jenis AM"
// @Success 201 {object} httpx.SingleResponse{data=FlagJenisAM}
// @Router /admin/am/flag-jenis [post]
func (h *KonfigurasiHandler) CreateFlagJenis(c *gin.Context) {
	var req FlagJenisRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, httpx.BadRequest("VALIDASI_GAGAL", err.Error()))
		return
	}
	aktif := true
	if req.IsAktif != nil {
		aktif = *req.IsAktif
	}
	var out FlagJenisAM
	err := h.pool.QueryRow(c.Request.Context(), `
		INSERT INTO flag_jenis_am (jenis, flag, keterangan, is_aktif)
		VALUES ($1, $2, $3, $4)
		RETURNING id, jenis, flag, keterangan, is_aktif, created_at, updated_at
	`, strings.TrimSpace(req.Jenis), strings.TrimSpace(req.Flag), req.Keterangan, aktif).Scan(
		&out.ID, &out.Jenis, &out.Flag, &out.Keterangan, &out.IsAktif, &out.CreatedAt, &out.UpdatedAt,
	)
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	httpx.Created(c, out)
}

// UpdateFlagJenis godoc
// @Summary Ubah Flag Jenis AM
// @Tags AM - Konfigurasi
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path int true "ID Flag Jenis AM"
// @Param request body FlagJenisRequest true "Data flag jenis AM"
// @Success 200 {object} httpx.SingleResponse{data=FlagJenisAM}
// @Router /admin/am/flag-jenis/{id} [put]
func (h *KonfigurasiHandler) UpdateFlagJenis(c *gin.Context) {
	id, ok := parsePositiveID(c, "id")
	if !ok {
		return
	}
	var req FlagJenisRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, httpx.BadRequest("VALIDASI_GAGAL", err.Error()))
		return
	}
	aktif := true
	if req.IsAktif != nil {
		aktif = *req.IsAktif
	}
	var out FlagJenisAM
	err := h.pool.QueryRow(c.Request.Context(), `
		UPDATE flag_jenis_am
		SET jenis = $1, flag = $2, keterangan = $3, is_aktif = $4, updated_at = CURRENT_TIMESTAMP
		WHERE id = $5
		RETURNING id, jenis, flag, keterangan, is_aktif, created_at, updated_at
	`, strings.TrimSpace(req.Jenis), strings.TrimSpace(req.Flag), req.Keterangan, aktif, id).Scan(
		&out.ID, &out.Jenis, &out.Flag, &out.Keterangan, &out.IsAktif, &out.CreatedAt, &out.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.WriteError(c, httpx.NotFound("FLAG_TIDAK_DITEMUKAN", "flag jenis AM tidak ditemukan"))
		return
	}
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	httpx.OK(c, out)
}

// DeleteFlagJenis godoc
// @Summary Hapus Flag Jenis AM
// @Tags AM - Konfigurasi
// @Security BearerAuth
// @Produce json
// @Param id path int true "ID Flag Jenis AM"
// @Success 200 {object} httpx.SingleResponse{data=map[string]string}
// @Router /admin/am/flag-jenis/{id} [delete]
func (h *KonfigurasiHandler) DeleteFlagJenis(c *gin.Context) {
	id, ok := parsePositiveID(c, "id")
	if !ok {
		return
	}
	tag, err := h.pool.Exec(c.Request.Context(), `DELETE FROM flag_jenis_am WHERE id = $1`, id)
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.WriteError(c, httpx.NotFound("FLAG_TIDAK_DITEMUKAN", "flag jenis AM tidak ditemukan"))
		return
	}
	httpx.OK(c, gin.H{"message": "flag jenis AM berhasil dihapus"})
}

// GetPengaturan godoc
// @Summary Ambil Pengaturan Jurnal & Proker AM
// @Tags AM - Konfigurasi
// @Security BearerAuth
// @Produce json
// @Param id_periode query int false "Filter ID Periode"
// @Success 200 {object} httpx.SingleResponse{data=PengaturanAM}
// @Router /am/pengaturan [get]
func (h *KonfigurasiHandler) GetPengaturan(c *gin.Context) {
	idPeriode, _ := strconv.Atoi(c.Query("id_periode"))
	var out PengaturanAM
	var err error
	if idPeriode > 0 {
		err = h.pool.QueryRow(c.Request.Context(), `
			SELECT id, id_periode, ketentuan_jurnal, batas_jurnal, ketentuan_proker, is_aktif, updated_by, updated_at
			FROM pengaturan_am WHERE id_periode = $1
		`, idPeriode).Scan(&out.ID, &out.IDPeriode, &out.KetentuanJurnal, &out.BatasJurnal, &out.KetentuanProker, &out.IsAktif, &out.UpdatedBy, &out.UpdatedAt)
	} else {
		err = h.pool.QueryRow(c.Request.Context(), `
			SELECT id, id_periode, ketentuan_jurnal, batas_jurnal, ketentuan_proker, is_aktif, updated_by, updated_at
			FROM pengaturan_am ORDER BY id DESC LIMIT 1
		`).Scan(&out.ID, &out.IDPeriode, &out.KetentuanJurnal, &out.BatasJurnal, &out.KetentuanProker, &out.IsAktif, &out.UpdatedBy, &out.UpdatedAt)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.OK(c, PengaturanAM{BatasJurnal: "Harian", IsAktif: true})
		return
	}
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	httpx.OK(c, out)
}

// UpsertPengaturan godoc
// @Summary Simpan Pengaturan Jurnal & Proker AM
// @Tags AM - Konfigurasi
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body PengaturanAMRequest true "Pengaturan Jurnal & Proker AM"
// @Success 200 {object} httpx.SingleResponse{data=PengaturanAM}
// @Router /admin/am/pengaturan [put]
func (h *KonfigurasiHandler) UpsertPengaturan(c *gin.Context) {
	actor, _ := middleware.ActorFrom(c)
	var req PengaturanAMRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, httpx.BadRequest("VALIDASI_GAGAL", err.Error()))
		return
	}
	batas := strings.TrimSpace(req.BatasJurnal)
	if batas == "" {
		batas = "Harian"
	}
	aktif := true
	if req.IsAktif != nil {
		aktif = *req.IsAktif
	}
	var out PengaturanAM
	var err error
	if req.IDPeriode != nil && *req.IDPeriode > 0 {
		err = h.pool.QueryRow(c.Request.Context(), `
			INSERT INTO pengaturan_am (id_periode, ketentuan_jurnal, batas_jurnal, ketentuan_proker, is_aktif, updated_by)
			VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (id_periode) DO UPDATE SET
				ketentuan_jurnal = EXCLUDED.ketentuan_jurnal,
				batas_jurnal     = EXCLUDED.batas_jurnal,
				ketentuan_proker = EXCLUDED.ketentuan_proker,
				is_aktif         = EXCLUDED.is_aktif,
				updated_by       = EXCLUDED.updated_by,
				updated_at       = CURRENT_TIMESTAMP
			RETURNING id, id_periode, ketentuan_jurnal, batas_jurnal, ketentuan_proker, is_aktif, updated_by, updated_at
		`, req.IDPeriode, req.KetentuanJurnal, batas, req.KetentuanProker, aktif, actor.UserID).Scan(
			&out.ID, &out.IDPeriode, &out.KetentuanJurnal, &out.BatasJurnal, &out.KetentuanProker, &out.IsAktif, &out.UpdatedBy, &out.UpdatedAt,
		)
	} else {
		var existingID int
		findErr := h.pool.QueryRow(c.Request.Context(), `SELECT id FROM pengaturan_am WHERE id_periode IS NULL LIMIT 1`).Scan(&existingID)
		if errors.Is(findErr, pgx.ErrNoRows) {
			err = h.pool.QueryRow(c.Request.Context(), `
				INSERT INTO pengaturan_am (ketentuan_jurnal, batas_jurnal, ketentuan_proker, is_aktif, updated_by)
				VALUES ($1, $2, $3, $4, $5)
				RETURNING id, id_periode, ketentuan_jurnal, batas_jurnal, ketentuan_proker, is_aktif, updated_by, updated_at
			`, req.KetentuanJurnal, batas, req.KetentuanProker, aktif, actor.UserID).Scan(
				&out.ID, &out.IDPeriode, &out.KetentuanJurnal, &out.BatasJurnal, &out.KetentuanProker, &out.IsAktif, &out.UpdatedBy, &out.UpdatedAt,
			)
		} else if findErr == nil {
			err = h.pool.QueryRow(c.Request.Context(), `
				UPDATE pengaturan_am
				SET ketentuan_jurnal = $1, batas_jurnal = $2, ketentuan_proker = $3, is_aktif = $4, updated_by = $5, updated_at = CURRENT_TIMESTAMP
				WHERE id = $6
				RETURNING id, id_periode, ketentuan_jurnal, batas_jurnal, ketentuan_proker, is_aktif, updated_by, updated_at
			`, req.KetentuanJurnal, batas, req.KetentuanProker, aktif, actor.UserID, existingID).Scan(
				&out.ID, &out.IDPeriode, &out.KetentuanJurnal, &out.BatasJurnal, &out.KetentuanProker, &out.IsAktif, &out.UpdatedBy, &out.UpdatedAt,
			)
		} else {
			err = findErr
		}
	}
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	httpx.OK(c, out)
}

// ListJenisBerkas godoc
// @Summary Daftar Jenis Berkas AM
// @Tags AM - Berkas
// @Security BearerAuth
// @Produce json
// @Success 200 {object} httpx.SingleResponse{data=[]JenisBerkasAM}
// @Router /am/jenis-berkas [get]
func (h *KonfigurasiHandler) ListJenisBerkas(c *gin.Context) {
	rows, err := h.pool.Query(c.Request.Context(), `
		SELECT id, kode, nama, keterangan, is_aktif, created_at FROM jenis_berkas_am ORDER BY id ASC
	`)
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	defer rows.Close()
	items := []JenisBerkasAM{}
	for rows.Next() {
		var it JenisBerkasAM
		if err := rows.Scan(&it.ID, &it.Kode, &it.Nama, &it.Keterangan, &it.IsAktif, &it.CreatedAt); err != nil {
			httpx.WriteError(c, err)
			return
		}
		items = append(items, it)
	}
	httpx.OK(c, items)
}

// CreateJenisBerkas godoc
// @Summary Tambah Jenis Berkas AM
// @Tags AM - Berkas
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body JenisBerkasRequest true "Data jenis berkas AM"
// @Success 201 {object} httpx.SingleResponse{data=JenisBerkasAM}
// @Router /admin/am/jenis-berkas [post]
func (h *KonfigurasiHandler) CreateJenisBerkas(c *gin.Context) {
	var req JenisBerkasRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, httpx.BadRequest("VALIDASI_GAGAL", err.Error()))
		return
	}
	aktif := true
	if req.IsAktif != nil {
		aktif = *req.IsAktif
	}
	var out JenisBerkasAM
	err := h.pool.QueryRow(c.Request.Context(), `
		INSERT INTO jenis_berkas_am (kode, nama, keterangan, is_aktif)
		VALUES ($1, $2, $3, $4)
		RETURNING id, kode, nama, keterangan, is_aktif, created_at
	`, strings.TrimSpace(req.Kode), strings.TrimSpace(req.Nama), req.Keterangan, aktif).Scan(
		&out.ID, &out.Kode, &out.Nama, &out.Keterangan, &out.IsAktif, &out.CreatedAt,
	)
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	httpx.Created(c, out)
}

// UpdateJenisBerkas godoc
// @Summary Ubah Jenis Berkas AM
// @Tags AM - Berkas
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path int true "ID Jenis Berkas"
// @Param request body JenisBerkasRequest true "Data jenis berkas AM"
// @Success 200 {object} httpx.SingleResponse{data=JenisBerkasAM}
// @Router /admin/am/jenis-berkas/{id} [put]
func (h *KonfigurasiHandler) UpdateJenisBerkas(c *gin.Context) {
	id, ok := parsePositiveID(c, "id")
	if !ok {
		return
	}
	var req JenisBerkasRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, httpx.BadRequest("VALIDASI_GAGAL", err.Error()))
		return
	}
	aktif := true
	if req.IsAktif != nil {
		aktif = *req.IsAktif
	}
	var out JenisBerkasAM
	err := h.pool.QueryRow(c.Request.Context(), `
		UPDATE jenis_berkas_am SET kode = $1, nama = $2, keterangan = $3, is_aktif = $4
		WHERE id = $5 RETURNING id, kode, nama, keterangan, is_aktif, created_at
	`, strings.TrimSpace(req.Kode), strings.TrimSpace(req.Nama), req.Keterangan, aktif, id).Scan(
		&out.ID, &out.Kode, &out.Nama, &out.Keterangan, &out.IsAktif, &out.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.WriteError(c, httpx.NotFound("JENIS_BERKAS_TIDAK_DITEMUKAN", "jenis berkas AM tidak ditemukan"))
		return
	}
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	httpx.OK(c, out)
}

// DeleteJenisBerkas godoc
// @Summary Hapus Jenis Berkas AM
// @Tags AM - Berkas
// @Security BearerAuth
// @Produce json
// @Param id path int true "ID Jenis Berkas"
// @Success 200 {object} httpx.SingleResponse{data=map[string]string}
// @Router /admin/am/jenis-berkas/{id} [delete]
func (h *KonfigurasiHandler) DeleteJenisBerkas(c *gin.Context) {
	id, ok := parsePositiveID(c, "id")
	if !ok {
		return
	}
	tag, err := h.pool.Exec(c.Request.Context(), `DELETE FROM jenis_berkas_am WHERE id = $1`, id)
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.WriteError(c, httpx.NotFound("JENIS_BERKAS_TIDAK_DITEMUKAN", "jenis berkas AM tidak ditemukan"))
		return
	}
	httpx.OK(c, gin.H{"message": "jenis berkas AM berhasil dihapus"})
}

// ListPrasyaratBerkas godoc
// @Summary Daftar Prasyarat Berkas AM
// @Tags AM - Berkas
// @Security BearerAuth
// @Produce json
// @Param id_periode query int false "Filter ID Periode"
// @Success 200 {object} httpx.SingleResponse{data=[]PrasyaratBerkasAM}
// @Router /am/prasyarat-berkas [get]
func (h *KonfigurasiHandler) ListPrasyaratBerkas(c *gin.Context) {
	idPeriode, _ := strconv.Atoi(c.Query("id_periode"))
	query := `
		SELECT pb.id, pb.id_periode, pb.id_jenis_berkas, jb.kode, jb.nama, pb.wajib, pb.keterangan, pb.created_at
		FROM prasyarat_berkas_am pb
		JOIN jenis_berkas_am jb ON pb.id_jenis_berkas = jb.id
		WHERE 1=1
	`
	var args []any
	if idPeriode > 0 {
		query += ` AND pb.id_periode = $1`
		args = append(args, idPeriode)
	}
	query += ` ORDER BY pb.id ASC`

	rows, err := h.pool.Query(c.Request.Context(), query, args...)
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	defer rows.Close()
	items := []PrasyaratBerkasAM{}
	for rows.Next() {
		var it PrasyaratBerkasAM
		if err := rows.Scan(&it.ID, &it.IDPeriode, &it.IDJenisBerkas, &it.KodeBerkas, &it.NamaBerkas, &it.Wajib, &it.Keterangan, &it.CreatedAt); err != nil {
			httpx.WriteError(c, err)
			return
		}
		items = append(items, it)
	}
	httpx.OK(c, items)
}

// UpsertPrasyaratBerkas godoc
// @Summary Atur Prasyarat Berkas AM
// @Tags AM - Berkas
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body PrasyaratBerkasRequest true "Data prasyarat berkas AM"
// @Success 200 {object} httpx.SingleResponse{data=PrasyaratBerkasAM}
// @Router /admin/am/prasyarat-berkas [post]
func (h *KonfigurasiHandler) UpsertPrasyaratBerkas(c *gin.Context) {
	var req PrasyaratBerkasRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, httpx.BadRequest("VALIDASI_GAGAL", err.Error()))
		return
	}
	wajib := true
	if req.Wajib != nil {
		wajib = *req.Wajib
	}
	var out PrasyaratBerkasAM
	err := h.pool.QueryRow(c.Request.Context(), `
		INSERT INTO prasyarat_berkas_am (id_periode, id_jenis_berkas, wajib, keterangan)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (id_periode, id_jenis_berkas) DO UPDATE SET
			wajib = EXCLUDED.wajib,
			keterangan = EXCLUDED.keterangan
		RETURNING id, id_periode, id_jenis_berkas, wajib, keterangan, created_at
	`, req.IDPeriode, req.IDJenisBerkas, wajib, req.Keterangan).Scan(
		&out.ID, &out.IDPeriode, &out.IDJenisBerkas, &out.Wajib, &out.Keterangan, &out.CreatedAt,
	)
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	httpx.OK(c, out)
}

// DeletePrasyaratBerkas godoc
// @Summary Hapus Prasyarat Berkas AM
// @Tags AM - Berkas
// @Security BearerAuth
// @Produce json
// @Param id path int true "ID Prasyarat Berkas"
// @Success 200 {object} httpx.SingleResponse{data=map[string]string}
// @Router /admin/am/prasyarat-berkas/{id} [delete]
func (h *KonfigurasiHandler) DeletePrasyaratBerkas(c *gin.Context) {
	id, ok := parsePositiveID(c, "id")
	if !ok {
		return
	}
	tag, err := h.pool.Exec(c.Request.Context(), `DELETE FROM prasyarat_berkas_am WHERE id = $1`, id)
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.WriteError(c, httpx.NotFound("PRASYARAT_TIDAK_DITEMUKAN", "prasyarat berkas AM tidak ditemukan"))
		return
	}
	httpx.OK(c, gin.H{"message": "prasyarat berkas AM berhasil dihapus"})
}
