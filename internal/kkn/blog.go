package kkn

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

// BlogKKN mewakili artikel blog kegiatan kelompok/desa KKN.
type BlogKKN struct {
	ID              int       `json:"id"`
	IDKelompokKKN   *int      `json:"id_kelompok_kkn,omitempty"`
	NamaKelompok    *string   `json:"nama_kelompok,omitempty"`
	IDTempatProgram *int      `json:"id_tempat_program,omitempty"`
	NamaDesa        *string   `json:"nama_desa,omitempty"`
	IDUser          int       `json:"id_user"`
	Penulis         string    `json:"penulis"`
	Judul           string    `json:"judul"`
	Isi             string    `json:"isi"`
	Lokasi          *string   `json:"lokasi,omitempty"`
	FotoURL         *string   `json:"foto_url,omitempty"`
	FotoNama        *string   `json:"foto_nama,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// BlogHandler menangani CRUD Blog KKN termasuk unggah foto.
type BlogHandler struct {
	pool           *pgxpool.Pool
	storage        storage.Storage
	maxUploadBytes int64
}

func NewBlogHandler(pool *pgxpool.Pool, st storage.Storage, maxUploadBytes int64) *BlogHandler {
	if maxUploadBytes <= 0 {
		maxUploadBytes = 5 * 1024 * 1024
	}
	return &BlogHandler{pool: pool, storage: st, maxUploadBytes: maxUploadBytes}
}

// ListBlog godoc
// @Summary Daftar Blog KKN
// @Tags KKN - Blog
// @Security BearerAuth
// @Produce json
// @Param id_kelompok_kkn query int false "Filter ID Kelompok KKN"
// @Param id_tempat_program query int false "Filter ID Desa/Tempat Program"
// @Param search query string false "Cari judul/isi/lokasi"
// @Success 200 {object} httpx.SingleResponse{data=[]BlogKKN}
// @Router /kkn/blog [get]
func (h *BlogHandler) ListBlog(c *gin.Context) {
	query := `
		SELECT b.id, b.id_kelompok_kkn, k.nama_kelompok, b.id_tempat_program, tp.nama,
		       b.id_user, COALESCE(m.nama, u.username), b.judul, b.isi, b.lokasi,
		       b.foto_url, b.foto_nama, b.created_at, b.updated_at
		FROM blog_kkn b
		JOIN users u ON b.id_user = u.id
		LEFT JOIN mahasiswa m ON m.id_user = u.id
		LEFT JOIN kelompok_kkn k ON b.id_kelompok_kkn = k.id
		LEFT JOIN tempat_program tp ON b.id_tempat_program = tp.id
		WHERE 1=1
	`
	var args []any
	idx := 1
	if v, _ := strconv.Atoi(c.Query("id_kelompok_kkn")); v > 0 {
		query += ` AND b.id_kelompok_kkn = $` + strconv.Itoa(idx)
		args = append(args, v)
		idx++
	}
	if v, _ := strconv.Atoi(c.Query("id_tempat_program")); v > 0 {
		query += ` AND b.id_tempat_program = $` + strconv.Itoa(idx)
		args = append(args, v)
		idx++
	}
	if s := strings.TrimSpace(c.Query("search")); s != "" {
		query += ` AND (b.judul ILIKE '%' || $` + strconv.Itoa(idx) + ` || '%' OR b.isi ILIKE '%' || $` + strconv.Itoa(idx) + ` || '%' OR COALESCE(b.lokasi,'') ILIKE '%' || $` + strconv.Itoa(idx) + ` || '%')`
		args = append(args, s)
		idx++
	}
	query += ` ORDER BY b.created_at DESC, b.id DESC`

	rows, err := h.pool.Query(c.Request.Context(), query, args...)
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	defer rows.Close()

	items := []BlogKKN{}
	for rows.Next() {
		var b BlogKKN
		if err := rows.Scan(
			&b.ID, &b.IDKelompokKKN, &b.NamaKelompok, &b.IDTempatProgram, &b.NamaDesa,
			&b.IDUser, &b.Penulis, &b.Judul, &b.Isi, &b.Lokasi,
			&b.FotoURL, &b.FotoNama, &b.CreatedAt, &b.UpdatedAt,
		); err != nil {
			httpx.WriteError(c, err)
			return
		}
		items = append(items, b)
	}
	httpx.OK(c, items)
}

// GetBlog godoc
// @Summary Detail Blog KKN
// @Tags KKN - Blog
// @Security BearerAuth
// @Produce json
// @Param id path int true "ID Blog"
// @Success 200 {object} httpx.SingleResponse{data=BlogKKN}
// @Router /kkn/blog/{id} [get]
func (h *BlogHandler) GetBlog(c *gin.Context) {
	id, ok := parsePositiveID(c, "id")
	if !ok {
		return
	}
	var b BlogKKN
	err := h.pool.QueryRow(c.Request.Context(), `
		SELECT b.id, b.id_kelompok_kkn, k.nama_kelompok, b.id_tempat_program, tp.nama,
		       b.id_user, COALESCE(m.nama, u.username), b.judul, b.isi, b.lokasi,
		       b.foto_url, b.foto_nama, b.created_at, b.updated_at
		FROM blog_kkn b
		JOIN users u ON b.id_user = u.id
		LEFT JOIN mahasiswa m ON m.id_user = u.id
		LEFT JOIN kelompok_kkn k ON b.id_kelompok_kkn = k.id
		LEFT JOIN tempat_program tp ON b.id_tempat_program = tp.id
		WHERE b.id = $1
	`, id).Scan(
		&b.ID, &b.IDKelompokKKN, &b.NamaKelompok, &b.IDTempatProgram, &b.NamaDesa,
		&b.IDUser, &b.Penulis, &b.Judul, &b.Isi, &b.Lokasi,
		&b.FotoURL, &b.FotoNama, &b.CreatedAt, &b.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.WriteError(c, httpx.NotFound("BLOG_TIDAK_DITEMUKAN", "artikel blog KKN tidak ditemukan"))
		return
	}
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	httpx.OK(c, b)
}

// CreateBlog godoc
// @Summary Buat Blog KKN (mendukung JSON atau multipart dengan foto)
// @Tags KKN - Blog
// @Security BearerAuth
// @Accept json,mpfd
// @Produce json
// @Success 201 {object} httpx.SingleResponse{data=BlogKKN}
// @Router /kkn/blog [post]
func (h *BlogHandler) CreateBlog(c *gin.Context) {
	actor, _ := middleware.ActorFrom(c)
	judul, isi, lokasi, idKelompok, idTempat, fotoURL, fotoNama, err := h.parseBlogInput(c)
	if err != nil {
		httpx.WriteError(c, err)
		return
	}

	var id int
	var createdAt, updatedAt time.Time
	err = h.pool.QueryRow(c.Request.Context(), `
		INSERT INTO blog_kkn (id_kelompok_kkn, id_tempat_program, id_user, judul, isi, lokasi, foto_url, foto_nama)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at, updated_at
	`, idKelompok, idTempat, actor.UserID, judul, isi, lokasi, fotoURL, fotoNama).Scan(&id, &createdAt, &updatedAt)
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}

	httpx.Created(c, BlogKKN{
		ID:              id,
		IDKelompokKKN:   idKelompok,
		IDTempatProgram: idTempat,
		IDUser:          actor.UserID,
		Judul:           judul,
		Isi:             isi,
		Lokasi:          lokasi,
		FotoURL:         fotoURL,
		FotoNama:        fotoNama,
		CreatedAt:       createdAt,
		UpdatedAt:       updatedAt,
	})
}

// UpdateBlog godoc
// @Summary Ubah Blog KKN
// @Tags KKN - Blog
// @Security BearerAuth
// @Accept json,mpfd
// @Produce json
// @Param id path int true "ID Blog"
// @Success 200 {object} httpx.SingleResponse{data=BlogKKN}
// @Router /kkn/blog/{id} [put]
func (h *BlogHandler) UpdateBlog(c *gin.Context) {
	actor, _ := middleware.ActorFrom(c)
	id, ok := parsePositiveID(c, "id")
	if !ok {
		return
	}

	var ownerID int
	var oldFotoURL, oldFotoNama *string
	err := h.pool.QueryRow(c.Request.Context(), `SELECT id_user, foto_url, foto_nama FROM blog_kkn WHERE id = $1`, id).Scan(&ownerID, &oldFotoURL, &oldFotoNama)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.WriteError(c, httpx.NotFound("BLOG_TIDAK_DITEMUKAN", "artikel blog KKN tidak ditemukan"))
		return
	}
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	if ownerID != actor.UserID && !actor.HasRole("admin", "pegawai") {
		httpx.WriteError(c, httpx.Forbidden("AKSES_DITOLAK", "anda tidak berhak mengubah artikel blog ini"))
		return
	}

	judul, isi, lokasi, idKelompok, idTempat, fotoURL, fotoNama, err := h.parseBlogInput(c)
	if err != nil {
		httpx.WriteError(c, err)
		return
	}
	if fotoURL == nil {
		fotoURL = oldFotoURL
		fotoNama = oldFotoNama
	}

	var updatedAt time.Time
	err = h.pool.QueryRow(c.Request.Context(), `
		UPDATE blog_kkn
		SET id_kelompok_kkn = $1, id_tempat_program = $2, judul = $3, isi = $4, lokasi = $5,
		    foto_url = $6, foto_nama = $7, updated_at = CURRENT_TIMESTAMP
		WHERE id = $8
		RETURNING updated_at
	`, idKelompok, idTempat, judul, isi, lokasi, fotoURL, fotoNama, id).Scan(&updatedAt)
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}

	httpx.OK(c, BlogKKN{
		ID:              id,
		IDKelompokKKN:   idKelompok,
		IDTempatProgram: idTempat,
		IDUser:          ownerID,
		Judul:           judul,
		Isi:             isi,
		Lokasi:          lokasi,
		FotoURL:         fotoURL,
		FotoNama:        fotoNama,
		UpdatedAt:       updatedAt,
	})
}

// DeleteBlog godoc
// @Summary Hapus Blog KKN
// @Tags KKN - Blog
// @Security BearerAuth
// @Produce json
// @Param id path int true "ID Blog"
// @Success 200 {object} httpx.SingleResponse{data=map[string]string}
// @Router /kkn/blog/{id} [delete]
func (h *BlogHandler) DeleteBlog(c *gin.Context) {
	actor, _ := middleware.ActorFrom(c)
	id, ok := parsePositiveID(c, "id")
	if !ok {
		return
	}
	var ownerID int
	var fotoURL *string
	err := h.pool.QueryRow(c.Request.Context(), `SELECT id_user, foto_url FROM blog_kkn WHERE id = $1`, id).Scan(&ownerID, &fotoURL)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.WriteError(c, httpx.NotFound("BLOG_TIDAK_DITEMUKAN", "artikel blog KKN tidak ditemukan"))
		return
	}
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	if ownerID != actor.UserID && !actor.HasRole("admin", "pegawai") {
		httpx.WriteError(c, httpx.Forbidden("AKSES_DITOLAK", "anda tidak berhak menghapus artikel blog ini"))
		return
	}

	if _, err := h.pool.Exec(c.Request.Context(), `DELETE FROM blog_kkn WHERE id = $1`, id); err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}
	if fotoURL != nil && *fotoURL != "" && h.storage != nil {
		_ = h.storage.Delete(c.Request.Context(), *fotoURL)
	}
	httpx.OK(c, gin.H{"message": "artikel blog KKN berhasil dihapus"})
}

// DownloadFotoBlog godoc
// @Summary Unduh/lihat foto Blog KKN
// @Tags KKN - Blog
// @Security BearerAuth
// @Produce octet-stream
// @Param id path int true "ID Blog"
// @Success 200 {file} binary
// @Router /kkn/blog/{id}/foto [get]
func (h *BlogHandler) DownloadFotoBlog(c *gin.Context) {
	id, ok := parsePositiveID(c, "id")
	if !ok {
		return
	}
	var fotoURL, fotoNama *string
	err := h.pool.QueryRow(c.Request.Context(), `SELECT foto_url, foto_nama FROM blog_kkn WHERE id = $1`, id).Scan(&fotoURL, &fotoNama)
	if errors.Is(err, pgx.ErrNoRows) || fotoURL == nil || *fotoURL == "" {
		httpx.WriteError(c, httpx.NotFound("FOTO_TIDAK_DITEMUKAN", "foto blog tidak ditemukan"))
		return
	}
	if err != nil {
		httpx.WriteError(c, database.MapError(err))
		return
	}

	rc, err := h.storage.Open(c.Request.Context(), *fotoURL)
	if err != nil {
		httpx.WriteError(c, httpx.NotFound("FILE_TIDAK_DITEMUKAN", "berkas foto tidak ditemukan di storage"))
		return
	}
	defer rc.Close()

	name := "foto_blog.jpg"
	if fotoNama != nil && *fotoNama != "" {
		name = *fotoNama
	}
	c.Header("Content-Disposition", fmt.Sprintf("inline; filename=%q", name))
	c.Status(http.StatusOK)
	_, _ = io.Copy(c.Writer, rc)
}

func (h *BlogHandler) parseBlogInput(c *gin.Context) (judul, isi string, lokasi *string, idKelompok, idTempat *int, fotoURL, fotoNama *string, err error) {
	ct := c.GetHeader("Content-Type")
	if strings.Contains(ct, "multipart/form-data") {
		judul = strings.TrimSpace(c.PostForm("judul"))
		isi = strings.TrimSpace(c.PostForm("isi"))
		if l := strings.TrimSpace(c.PostForm("lokasi")); l != "" {
			lokasi = &l
		}
		if v, e := strconv.Atoi(c.PostForm("id_kelompok_kkn")); e == nil && v > 0 {
			idKelompok = &v
		}
		if v, e := strconv.Atoi(c.PostForm("id_tempat_program")); e == nil && v > 0 {
			idTempat = &v
		}
		fileHeader, fErr := c.FormFile("foto")
		if fErr == nil && fileHeader != nil {
			if fileHeader.Size > h.maxUploadBytes {
				return "", "", nil, nil, nil, nil, nil, httpx.BadRequest("UKURAN_FILE_TERLALU_BESAR", "ukuran foto melebihi batas maksimal")
			}
			ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
			if ext != ".jpg" && ext != ".jpeg" && ext != ".png" && ext != ".webp" {
				return "", "", nil, nil, nil, nil, nil, httpx.Unprocessable("FORMAT_FOTO_TIDAK_VALID", "format foto harus jpg, jpeg, png, atau webp")
			}
			f, openErr := fileHeader.Open()
			if openErr != nil {
				return "", "", nil, nil, nil, nil, nil, httpx.BadRequest("BACA_FILE_GAGAL", "gagal membuka file foto")
			}
			defer f.Close()
			relPath := filepath.ToSlash(filepath.Join("blog_kkn", uuid.NewString()+ext))
			if h.storage != nil {
				if _, saveErr := h.storage.Save(c.Request.Context(), relPath, f); saveErr != nil {
					return "", "", nil, nil, nil, nil, nil, fmt.Errorf("simpan foto blog: %w", saveErr)
				}
			}
			origName := filepath.Base(fileHeader.Filename)
			fotoURL = &relPath
			fotoNama = &origName
		}
	} else {
		var body struct {
			IDKelompokKKN   *int    `json:"id_kelompok_kkn"`
			IDTempatProgram *int    `json:"id_tempat_program"`
			Judul           string  `json:"judul"`
			Isi             string  `json:"isi"`
			Lokasi          *string `json:"lokasi"`
		}
		if bindErr := c.ShouldBindJSON(&body); bindErr != nil {
			return "", "", nil, nil, nil, nil, nil, httpx.BadRequest("VALIDASI_GAGAL", bindErr.Error())
		}
		judul = strings.TrimSpace(body.Judul)
		isi = strings.TrimSpace(body.Isi)
		lokasi = body.Lokasi
		idKelompok = body.IDKelompokKKN
		idTempat = body.IDTempatProgram
	}

	if judul == "" || isi == "" {
		return "", "", nil, nil, nil, nil, nil, httpx.BadRequest("VALIDASI_GAGAL", "judul dan isi blog wajib diisi")
	}
	return judul, isi, lokasi, idKelompok, idTempat, fotoURL, fotoNama, nil
}
