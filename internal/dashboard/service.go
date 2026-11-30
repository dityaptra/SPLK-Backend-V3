package dashboard

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"splk-backend/internal/middleware"
)

// Service mendefinisikan logika bisnis untuk penyediaan statistik dashboard.
type Service interface {
	GetDashboardStats(ctx context.Context, actor middleware.Actor) (*DashboardStatsResponse, error)
	GetDashboardMagang(ctx context.Context, actor middleware.Actor) (*DashboardAdminMagangResponse, error)
}

type service struct {
	repo Repository
	pool *pgxpool.Pool
}

// NewService membuat instance Service baru untuk dashboard.
func NewService(repo Repository, pool *pgxpool.Pool) Service {
	return &service{
		repo: repo,
		pool: pool,
	}
}

// GetDashboardStats mengumpulkan ringkasan agregat dan metrik personal pengguna.
func (s *service) GetDashboardStats(ctx context.Context, actor middleware.Actor) (*DashboardStatsResponse, error) {
	pengguna, err := s.repo.GetRingkasanPengguna(ctx, s.pool)
	if err != nil {
		return nil, fmt.Errorf("ambil ringkasan pengguna: %w", err)
	}

	program, err := s.repo.GetRingkasanProgram(ctx, s.pool)
	if err != nil {
		return nil, fmt.Errorf("ambil ringkasan program: %w", err)
	}

	status, err := s.repo.GetRingkasanStatus(ctx, s.pool)
	if err != nil {
		return nil, fmt.Errorf("ambil ringkasan status: %w", err)
	}

	tempat, err := s.repo.GetRingkasanTempat(ctx, s.pool)
	if err != nil {
		return nil, fmt.Errorf("ambil ringkasan tempat: %w", err)
	}

	kegiatan, err := s.repo.GetRingkasanKegiatan(ctx, s.pool)
	if err != nil {
		return nil, fmt.Errorf("ambil ringkasan kegiatan: %w", err)
	}

	nilai, err := s.repo.GetRingkasanNilai(ctx, s.pool)
	if err != nil {
		return nil, fmt.Errorf("ambil ringkasan nilai: %w", err)
	}

	periodeAktif, err := s.repo.GetPeriodeAktif(ctx, s.pool)
	if err != nil {
		return nil, fmt.Errorf("ambil periode aktif: %w", err)
	}

	dashboardMagang, err := s.repo.GetDashboardMagang(ctx, s.pool)
	if err != nil {
		return nil, fmt.Errorf("ambil dashboard magang: %w", err)
	}

	userContext, err := s.repo.GetUserContextStats(ctx, s.pool, actor)
	if err != nil {
		return nil, fmt.Errorf("ambil konteks user: %w", err)
	}

	return &DashboardStatsResponse{
		RingkasanPengguna: pengguna,
		RingkasanProgram:  program,
		RingkasanStatus:   status,
		RingkasanTempat:   tempat,
		RingkasanKegiatan: kegiatan,
		RingkasanNilai:    nilai,
		PeriodeAktif:      periodeAktif,
		DashboardMagang:   dashboardMagang,
		UserContext:       userContext,
	}, nil
}

// GetDashboardMagang mengumpulkan data statistik khusus untuk halaman Dashboard Admin/Operator Magang.
func (s *service) GetDashboardMagang(ctx context.Context, actor middleware.Actor) (*DashboardAdminMagangResponse, error) {
	magang, err := s.repo.GetDashboardMagang(ctx, s.pool)
	if err != nil {
		return nil, fmt.Errorf("ambil dashboard magang: %w", err)
	}
	return &magang, nil
}
