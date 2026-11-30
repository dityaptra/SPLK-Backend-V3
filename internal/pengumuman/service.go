package pengumuman

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"splk-backend/internal/config"
	"splk-backend/internal/database"
	"splk-backend/internal/middleware"
	"splk-backend/internal/platform/httpx"
	"splk-backend/internal/platform/storage"
)

// ActivityLogger mendefinisikan antarmuka pencatatan log audit aktivitas.
type ActivityLogger interface {
	Log(ctx context.Context, userID int, action string, status bool, ip, userAgent string) error
}

// Service mendefinisikan seluruh use-case untuk pengelolaan pengumuman.
type Service interface {
	CreatePengumuman(ctx context.Context, actor middleware.Actor, req CreatePengumumanRequest, ip, ua string) (*PengumumanResponse, error)
	UpdatePengumuman(ctx context.Context, actor middleware.Actor, id int, req UpdatePengumumanRequest, ip, ua string) (*PengumumanResponse, error)
	DeletePengumuman(ctx context.Context, actor middleware.Actor, id int, ip, ua string) error
	GetPengumumanByID(ctx context.Context, actor middleware.Actor, id int) (*PengumumanResponse, error)
	ListPengumumanAdmin(ctx context.Context, actor middleware.Actor, filter PengumumanFilter, p httpx.Pagination) ([]PengumumanResponse, httpx.PaginationMeta, error)
	ListPengumumanUser(ctx context.Context, actor middleware.Actor, filter PengumumanFilter, p httpx.Pagination) ([]PengumumanResponse, httpx.PaginationMeta, error)
	UploadLampiran(ctx context.Context, actor middleware.Actor, id int, filename string, size int64, fileReader io.ReadSeeker, ip, ua string) (*PengumumanResponse, error)
	DownloadLampiran(ctx context.Context, actor middleware.Actor, id int) (io.ReadCloser, *PengumumanDetail, error)
	DeleteLampiran(ctx context.Context, actor middleware.Actor, id int, ip, ua string) (*PengumumanResponse, error)
}

type service struct {
	repo           Repository
	pool           *pgxpool.Pool
	storage        storage.Storage
	logger         ActivityLogger
	maxUploadBytes int64
}

// NewService membuat instance baru pengumuman Service.
func NewService(repo Repository, pool *pgxpool.Pool, st storage.Storage, logger ActivityLogger, cfg *config.Config) Service {
	maxBytes := int64(5 * 1024 * 1024) // Default 5 MB sesuai UI form
	if cfg != nil && cfg.MaxUploadMB > 0 {
		maxBytes = cfg.MaxUploadMB * 1024 * 1024
	}
	return &service{
		repo:           repo,
		pool:           pool,
		storage:        st,
		logger:         logger,
		maxUploadBytes: maxBytes,
	}
}

// ValidateLampiranFile memvalidasi ukuran dan format file lampiran pengumuman.
// Format yang didukung: JPG, PNG, PDF, DOC, dan DOCX (maksimal 5 MB).
func ValidateLampiranFile(filename string, size int64, maxBytes int64) error {
	if size <= 0 {
		return httpx.BadRequest("FILE_KOSONG", "file lampiran tidak boleh kosong")
	}
	if maxBytes <= 0 {
		maxBytes = 5 * 1024 * 1024
	}
	if size > maxBytes {
		return httpx.Unprocessable("FILE_TERLALU_BESAR", fmt.Sprintf("ukuran file lampiran melebihi batas maksimal (%d MB)", maxBytes/(1024*1024)))
	}
	ext := strings.ToLower(filepath.Ext(filename))
	allowed := map[string]bool{
		".jpg":  true,
		".jpeg": true,
		".png":  true,
		".pdf":  true,
		".doc":  true,
		".docx": true,
	}
	if !allowed[ext] {
		return httpx.Unprocessable("FORMAT_FILE_TIDAK_DIDUKUNG", "format file tidak didukung. Format yang diizinkan: JPG, PNG, PDF, DOC, DOCX")
	}
	return nil
}

func (s *service) CreatePengumuman(ctx context.Context, actor middleware.Actor, req CreatePengumumanRequest, ip, ua string) (*PengumumanResponse, error) {
	if !actor.HasRole("admin", "pegawai") {
		return nil, httpx.Forbidden("HAK_AKSES_DITOLAK", "hanya admin atau operator yang dapat membuat pengumuman")
	}

	judul := strings.TrimSpace(req.Judul)
	if judul == "" {
		return nil, httpx.BadRequest("JUDUL_WAJIB", "judul pengumuman wajib diisi")
	}

	isi := strings.TrimSpace(req.Isi)
	if isi == "" {
		return nil, httpx.BadRequest("ISI_WAJIB", "isi pengumuman wajib diisi")
	}

	status := NormalizeStatus(req.Status)

	var targetRole *string
	if req.TargetRole != nil {
		tr := strings.TrimSpace(*req.TargetRole)
		if tr != "" {
			targetRole = &tr
		}
	}

	p := &Pengumuman{
		Judul:         judul,
		Isi:           isi,
		Status:        status,
		LampiranURL:   req.LampiranURL,
		LampiranNama:  req.LampiranNama,
		DibuatOleh:    &actor.UserID,
		TanggalTerbit: time.Now(),
		TargetRole:    targetRole,
	}

	if err := s.repo.Create(ctx, s.pool, p); err != nil {
		return nil, database.MapError(err)
	}

	if s.logger != nil {
		_ = s.logger.Log(ctx, actor.UserID, "buat_pengumuman", true, ip, ua)
	}

	detail, err := s.repo.FindByID(ctx, s.pool, p.ID)
	if err != nil {
		return nil, fmt.Errorf("ambil detail pengumuman setelah buat: %w", err)
	}
	if detail == nil {
		resp := ToResponse(PengumumanDetail{
			ID:            p.ID,
			Judul:         p.Judul,
			Isi:           p.Isi,
			Status:        p.Status,
			LampiranURL:   p.LampiranURL,
			LampiranNama:  p.LampiranNama,
			DibuatOleh:    p.DibuatOleh,
			TanggalTerbit: p.TanggalTerbit,
			TargetRole:    p.TargetRole,
		})
		return &resp, nil
	}

	resp := ToResponse(*detail)
	return &resp, nil
}

func (s *service) UpdatePengumuman(ctx context.Context, actor middleware.Actor, id int, req UpdatePengumumanRequest, ip, ua string) (*PengumumanResponse, error) {
	if !actor.HasRole("admin", "pegawai") {
		return nil, httpx.Forbidden("HAK_AKSES_DITOLAK", "hanya admin atau operator yang dapat memperbarui pengumuman")
	}

	existing, err := s.repo.FindByID(ctx, s.pool, id)
	if err != nil {
		return nil, fmt.Errorf("cek keberadaan pengumuman: %w", err)
	}
	if existing == nil {
		return nil, httpx.NotFound("PENGUMUMAN_TIDAK_DITEMUKAN", "pengumuman tidak ditemukan")
	}

	judul := strings.TrimSpace(req.Judul)
	if judul == "" {
		return nil, httpx.BadRequest("JUDUL_WAJIB", "judul pengumuman wajib diisi")
	}

	isi := strings.TrimSpace(req.Isi)
	if isi == "" {
		return nil, httpx.BadRequest("ISI_WAJIB", "isi pengumuman wajib diisi")
	}

	status := existing.Status
	if strings.TrimSpace(req.Status) != "" {
		status = NormalizeStatus(req.Status)
	}

	var targetRole *string
	if req.TargetRole != nil {
		tr := strings.TrimSpace(*req.TargetRole)
		if tr != "" {
			targetRole = &tr
		}
	}

	lampiranURL := existing.LampiranURL
	if req.LampiranURL != nil {
		lampiranURL = req.LampiranURL
	}
	lampiranNama := existing.LampiranNama
	if req.LampiranNama != nil {
		lampiranNama = req.LampiranNama
	}

	p := &Pengumuman{
		ID:           id,
		Judul:        judul,
		Isi:          isi,
		Status:       status,
		LampiranURL:  lampiranURL,
		LampiranNama: lampiranNama,
		TargetRole:   targetRole,
	}

	if err := s.repo.Update(ctx, s.pool, p); err != nil {
		return nil, database.MapError(err)
	}

	if s.logger != nil {
		_ = s.logger.Log(ctx, actor.UserID, "update_pengumuman", true, ip, ua)
	}

	updated, err := s.repo.FindByID(ctx, s.pool, id)
	if err != nil {
		return nil, fmt.Errorf("ambil detail pengumuman setelah update: %w", err)
	}
	resp := ToResponse(*updated)
	return &resp, nil
}

func (s *service) DeletePengumuman(ctx context.Context, actor middleware.Actor, id int, ip, ua string) error {
	if !actor.HasRole("admin", "pegawai") {
		return httpx.Forbidden("HAK_AKSES_DITOLAK", "hanya admin atau operator yang dapat menghapus pengumuman")
	}

	existing, err := s.repo.FindByID(ctx, s.pool, id)
	if err != nil {
		return fmt.Errorf("cek keberadaan pengumuman: %w", err)
	}
	if existing == nil {
		return httpx.NotFound("PENGUMUMAN_TIDAK_DITEMUKAN", "pengumuman tidak ditemukan")
	}

	// Hapus file fisik lampiran jika ada
	if s.storage != nil && existing.LampiranURL != nil && *existing.LampiranURL != "" {
		_ = s.storage.Delete(ctx, *existing.LampiranURL)
	}

	if err := s.repo.Delete(ctx, s.pool, id); err != nil {
		return database.MapError(err)
	}

	if s.logger != nil {
		_ = s.logger.Log(ctx, actor.UserID, "hapus_pengumuman", true, ip, ua)
	}

	return nil
}

func (s *service) GetPengumumanByID(ctx context.Context, actor middleware.Actor, id int) (*PengumumanResponse, error) {
	p, err := s.repo.FindByID(ctx, s.pool, id)
	if err != nil {
		return nil, fmt.Errorf("ambil pengumuman: %w", err)
	}
	if p == nil {
		return nil, httpx.NotFound("PENGUMUMAN_TIDAK_DITEMUKAN", "pengumuman tidak ditemukan")
	}

	// Jika bukan admin/pegawai:
	// 1. Pengumuman harus berstatus 'publish'
	// 2. Jika target_role diset, aktor harus memiliki role tersebut
	if !actor.HasRole("admin", "pegawai") {
		if p.Status != "publish" {
			return nil, httpx.NotFound("PENGUMUMAN_TIDAK_DITEMUKAN", "pengumuman tidak ditemukan")
		}
		if p.TargetRole != nil && *p.TargetRole != "" && !actor.HasRole(*p.TargetRole) {
			return nil, httpx.NotFound("PENGUMUMAN_TIDAK_DITEMUKAN", "pengumuman tidak ditemukan")
		}
	}

	resp := ToResponse(*p)
	return &resp, nil
}

func (s *service) ListPengumumanAdmin(ctx context.Context, actor middleware.Actor, filter PengumumanFilter, p httpx.Pagination) ([]PengumumanResponse, httpx.PaginationMeta, error) {
	if !actor.HasRole("admin", "pegawai") {
		return nil, httpx.PaginationMeta{}, httpx.Forbidden("HAK_AKSES_DITOLAK", "hanya admin atau operator yang dapat mengakses rute ini")
	}

	list, total, err := s.repo.ListAdmin(ctx, s.pool, filter, p)
	if err != nil {
		return nil, httpx.PaginationMeta{}, fmt.Errorf("daftar pengumuman admin: %w", err)
	}

	meta := httpx.PaginationMeta{
		Page:  p.Page,
		Limit: p.Limit,
		Total: total,
	}
	return ToResponses(list), meta, nil
}

func (s *service) ListPengumumanUser(ctx context.Context, actor middleware.Actor, filter PengumumanFilter, p httpx.Pagination) ([]PengumumanResponse, httpx.PaginationMeta, error) {
	// Jika admin/pegawai memanggil endpoint umum, tampilkan seluruhnya
	if actor.HasRole("admin", "pegawai") {
		return s.ListPengumumanAdmin(ctx, actor, filter, p)
	}

	list, total, err := s.repo.ListForRoles(ctx, s.pool, actor.Roles, filter, p)
	if err != nil {
		return nil, httpx.PaginationMeta{}, fmt.Errorf("daftar pengumuman user: %w", err)
	}

	meta := httpx.PaginationMeta{
		Page:  p.Page,
		Limit: p.Limit,
		Total: total,
	}
	return ToResponses(list), meta, nil
}

func (s *service) UploadLampiran(ctx context.Context, actor middleware.Actor, id int, filename string, size int64, fileReader io.ReadSeeker, ip, ua string) (*PengumumanResponse, error) {
	if !actor.HasRole("admin", "pegawai") {
		return nil, httpx.Forbidden("HAK_AKSES_DITOLAK", "hanya admin atau operator yang dapat mengunggah lampiran pengumuman")
	}

	existing, err := s.repo.FindByID(ctx, s.pool, id)
	if err != nil {
		return nil, fmt.Errorf("ambil pengumuman: %w", err)
	}
	if existing == nil {
		return nil, httpx.NotFound("PENGUMUMAN_TIDAK_DITEMUKAN", "pengumuman tidak ditemukan")
	}

	if err := ValidateLampiranFile(filename, size, s.maxUploadBytes); err != nil {
		return nil, err
	}

	if s.storage == nil {
		return nil, fmt.Errorf("penyimpanan file belum dikonfigurasi")
	}

	ext := strings.ToLower(filepath.Ext(filename))
	cleanBase := strings.TrimSuffix(filepath.Base(filename), ext)
	relPath := fmt.Sprintf("pengumuman/%d_%s_%s%s", id, uuid.New().String()[:8], cleanBase, ext)

	if _, err := s.storage.Save(ctx, relPath, fileReader); err != nil {
		return nil, fmt.Errorf("simpan file lampiran: %w", err)
	}

	// Hapus file fisik lama jika ada
	if existing.LampiranURL != nil && *existing.LampiranURL != "" {
		_ = s.storage.Delete(ctx, *existing.LampiranURL)
	}

	if err := s.repo.UpdateLampiran(ctx, s.pool, id, &relPath, &filename); err != nil {
		_ = s.storage.Delete(ctx, relPath)
		return nil, fmt.Errorf("update lampiran pengumuman: %w", err)
	}

	if s.logger != nil {
		_ = s.logger.Log(ctx, actor.UserID, "upload_lampiran_pengumuman", true, ip, ua)
	}

	updated, err := s.repo.FindByID(ctx, s.pool, id)
	if err != nil {
		return nil, fmt.Errorf("ambil detail setelah upload: %w", err)
	}
	resp := ToResponse(*updated)
	return &resp, nil
}

func (s *service) DownloadLampiran(ctx context.Context, actor middleware.Actor, id int) (io.ReadCloser, *PengumumanDetail, error) {
	p, err := s.repo.FindByID(ctx, s.pool, id)
	if err != nil {
		return nil, nil, fmt.Errorf("ambil pengumuman: %w", err)
	}
	if p == nil {
		return nil, nil, httpx.NotFound("PENGUMUMAN_TIDAK_DITEMUKAN", "pengumuman tidak ditemukan")
	}

	// Cek hak akses pembacaan
	if !actor.HasRole("admin", "pegawai") {
		if p.Status != "publish" {
			return nil, nil, httpx.NotFound("PENGUMUMAN_TIDAK_DITEMUKAN", "pengumuman tidak ditemukan")
		}
		if p.TargetRole != nil && *p.TargetRole != "" && !actor.HasRole(*p.TargetRole) {
			return nil, nil, httpx.NotFound("PENGUMUMAN_TIDAK_DITEMUKAN", "pengumuman tidak ditemukan")
		}
	}

	if p.LampiranURL == nil || *p.LampiranURL == "" {
		return nil, nil, httpx.NotFound("LAMPIRAN_TIDAK_TERSEDIA", "pengumuman ini tidak memiliki berkas lampiran")
	}

	if s.storage == nil {
		return nil, nil, fmt.Errorf("penyimpanan file belum dikonfigurasi")
	}

	rc, err := s.storage.Open(ctx, *p.LampiranURL)
	if err != nil {
		return nil, nil, httpx.NotFound("FILE_TIDAK_DITEMUKAN", "berkas fisik lampiran tidak ditemukan di penyimpanan")
	}

	return rc, p, nil
}

func (s *service) DeleteLampiran(ctx context.Context, actor middleware.Actor, id int, ip, ua string) (*PengumumanResponse, error) {
	if !actor.HasRole("admin", "pegawai") {
		return nil, httpx.Forbidden("HAK_AKSES_DITOLAK", "hanya admin atau operator yang dapat menghapus lampiran")
	}

	existing, err := s.repo.FindByID(ctx, s.pool, id)
	if err != nil {
		return nil, fmt.Errorf("ambil pengumuman: %w", err)
	}
	if existing == nil {
		return nil, httpx.NotFound("PENGUMUMAN_TIDAK_DITEMUKAN", "pengumuman tidak ditemukan")
	}

	if existing.LampiranURL != nil && *existing.LampiranURL != "" && s.storage != nil {
		_ = s.storage.Delete(ctx, *existing.LampiranURL)
	}

	if err := s.repo.UpdateLampiran(ctx, s.pool, id, nil, nil); err != nil {
		return nil, fmt.Errorf("hapus data lampiran: %w", err)
	}

	if s.logger != nil {
		_ = s.logger.Log(ctx, actor.UserID, "hapus_lampiran_pengumuman", true, ip, ua)
	}

	updated, err := s.repo.FindByID(ctx, s.pool, id)
	if err != nil {
		return nil, fmt.Errorf("ambil detail setelah hapus lampiran: %w", err)
	}
	resp := ToResponse(*updated)
	return &resp, nil
}
