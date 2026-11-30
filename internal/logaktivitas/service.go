package logaktivitas

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"splk-backend/internal/middleware"
	"splk-backend/internal/platform/httpx"
)

// Service mendefinisikan logika bisnis untuk membaca log aktivitas.
type Service interface {
	ListLogs(ctx context.Context, actor middleware.Actor, filter LogAktivitasFilter, p httpx.Pagination) ([]LogAktivitasResponse, httpx.PaginationMeta, error)
	GetLogByID(ctx context.Context, actor middleware.Actor, id int) (*LogAktivitasResponse, error)
}

type service struct {
	repo Repository
	pool *pgxpool.Pool
}

// NewService membuat instance Service baru untuk log aktivitas.
func NewService(repo Repository, pool *pgxpool.Pool) Service {
	return &service{
		repo: repo,
		pool: pool,
	}
}

// ListLogs mengambil daftar log aktivitas dengan pembatasan hak akses berbasis peran.
// Admin dan Pegawai dapat melihat seluruh log sistem atau memfilter berdasarkan user tertentu.
// Peran lainnya (Mahasiswa, Dosen, Pembimbing Lapangan) hanya dapat melihat log miliknya sendiri.
func (s *service) ListLogs(ctx context.Context, actor middleware.Actor, filter LogAktivitasFilter, p httpx.Pagination) ([]LogAktivitasResponse, httpx.PaginationMeta, error) {
	isPrivileged := actor.HasRole("admin", "pegawai")
	if !isPrivileged {
		// Kunci filter hanya ke UserID milik aktor saat ini
		filter.IDUser = &actor.UserID
	}

	items, total, err := s.repo.List(ctx, s.pool, filter, p)
	if err != nil {
		return nil, httpx.PaginationMeta{}, fmt.Errorf("list logs: %w", err)
	}

	meta := httpx.PaginationMeta{
		Page:  p.Page,
		Limit: p.Limit,
		Total: total,
	}

	return items, meta, nil
}

// GetLogByID mengambil detail satu entri log aktivitas.
// Pengguna non-privileged hanya dapat melihat log jika log tersebut milik dirinya sendiri.
func (s *service) GetLogByID(ctx context.Context, actor middleware.Actor, id int) (*LogAktivitasResponse, error) {
	log, err := s.repo.GetByID(ctx, s.pool, id)
	if err != nil {
		return nil, fmt.Errorf("get log by id: %w", err)
	}
	if log == nil {
		return nil, httpx.NotFound("LOG_NOT_FOUND", "log aktivitas tidak ditemukan")
	}

	isPrivileged := actor.HasRole("admin", "pegawai")
	if !isPrivileged && log.IDUser != actor.UserID {
		return nil, httpx.Forbidden("FORBIDDEN", "tidak memiliki izin untuk melihat log aktivitas pengguna lain")
	}

	return log, nil
}
