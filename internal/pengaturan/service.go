package pengaturan

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"

	"splk-backend/internal/middleware"
	"splk-backend/internal/platform/httpx"
)

// Service mendefinisikan logika bisnis pengaturan sistem.
type Service interface {
	GetPengaturan(ctx context.Context, actor middleware.Actor, program string) (*PengaturanResponse, error)
	UpdatePengaturan(ctx context.Context, actor middleware.Actor, program string, req UpdatePengaturanRequest) (*PengaturanResponse, error)
}

type service struct {
	repo Repository
	pool *pgxpool.Pool
}

// NewService membuat instance Service pengaturan sistem.
func NewService(repo Repository, pool *pgxpool.Pool) Service {
	return &service{repo: repo, pool: pool}
}

func normalizeProgram(program string) string {
	p := strings.ToLower(strings.TrimSpace(program))
	if p == "" {
		return "magang"
	}
	if p == "am" {
		return "asistensi_mengajar"
	}
	return p
}

func isValidProgram(p string) bool {
	return p == "magang" || p == "kkn" || p == "asistensi_mengajar"
}

func isValidBatasJurnal(b string) bool {
	return b == BatasHarian || b == BatasMingguan || b == BatasBulanan
}

func (s *service) GetPengaturan(ctx context.Context, actor middleware.Actor, program string) (*PengaturanResponse, error) {
	if !actor.HasRole("admin", "pegawai") {
		return nil, httpx.Forbidden("AKSES_DITOLAK", "hanya admin atau pegawai/PIC yang dapat melihat pengaturan sistem")
	}

	prog := normalizeProgram(program)
	if !isValidProgram(prog) {
		return nil, httpx.Unprocessable("PROGRAM_TIDAK_VALID", "jenis_program harus magang, asistensi_mengajar, atau kkn")
	}

	existing, err := s.repo.GetByProgram(ctx, s.pool, prog)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return &PengaturanResponse{
			JenisProgram:     prog,
			BatasInputJurnal: BatasHarian,
		}, nil
	}

	res := ToResponse(*existing)
	return &res, nil
}

func (s *service) UpdatePengaturan(ctx context.Context, actor middleware.Actor, program string, req UpdatePengaturanRequest) (*PengaturanResponse, error) {
	if !actor.HasRole("admin", "pegawai") {
		return nil, httpx.Forbidden("AKSES_DITOLAK", "hanya admin atau pegawai/PIC yang dapat mengubah pengaturan sistem")
	}

	rawProg := program
	if strings.TrimSpace(req.JenisProgram) != "" {
		rawProg = req.JenisProgram
	}
	prog := normalizeProgram(rawProg)
	if !isValidProgram(prog) {
		return nil, httpx.Unprocessable("PROGRAM_TIDAK_VALID", "jenis_program harus magang, asistensi_mengajar, atau kkn")
	}

	batas := strings.TrimSpace(req.BatasInputJurnal)
	if !isValidBatasJurnal(batas) {
		return nil, httpx.Unprocessable("BATAS_JURNAL_TIDAK_VALID", "batas_input_jurnal harus bernilai Harian, Mingguan, atau Bulanan")
	}

	existing, err := s.repo.GetByProgram(ctx, s.pool, prog)
	if err != nil {
		return nil, err
	}

	passwordEmail := strings.TrimSpace(req.PasswordEmail)
	if passwordEmail == "" && existing != nil {
		passwordEmail = existing.PasswordEmail
	}

	updatedBy := actor.UserID
	model := &PengaturanSistem{
		JenisProgram:     prog,
		UsernameEmail:    strings.TrimSpace(req.UsernameEmail),
		PasswordEmail:    passwordEmail,
		IsiPesanEmail:    req.IsiPesanEmail,
		BatasInputJurnal: batas,
		UpdatedBy:        &updatedBy,
	}

	if err := s.repo.Upsert(ctx, s.pool, model); err != nil {
		return nil, err
	}

	res := ToResponse(*model)
	return &res, nil
}
