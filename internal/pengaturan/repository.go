package pengaturan

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"splk-backend/internal/database"
)

// Repository mendefinisikan operasi database untuk pengaturan_sistem.
type Repository interface {
	GetByProgram(ctx context.Context, db database.DBTX, program string) (*PengaturanSistem, error)
	Upsert(ctx context.Context, db database.DBTX, p *PengaturanSistem) error
}

// PostgresRepository mengimplementasikan Repository menggunakan pgx.
type PostgresRepository struct{}

// NewRepository membuat instance PostgresRepository baru.
func NewRepository() Repository {
	return &PostgresRepository{}
}

func (r *PostgresRepository) GetByProgram(ctx context.Context, db database.DBTX, program string) (*PengaturanSistem, error) {
	query := `
		SELECT id, jenis_program, username_email, password_email, isi_pesan_email, batas_input_jurnal, updated_by, updated_at
		FROM pengaturan_sistem
		WHERE jenis_program = $1
	`
	var p PengaturanSistem
	err := db.QueryRow(ctx, query, program).Scan(
		&p.ID, &p.JenisProgram, &p.UsernameEmail, &p.PasswordEmail,
		&p.IsiPesanEmail, &p.BatasInputJurnal, &p.UpdatedBy, &p.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("ambil pengaturan program %s: %w", program, err)
	}
	return &p, nil
}

func (r *PostgresRepository) Upsert(ctx context.Context, db database.DBTX, p *PengaturanSistem) error {
	query := `
		INSERT INTO pengaturan_sistem (
			jenis_program, username_email, password_email, isi_pesan_email, batas_input_jurnal, updated_by, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, CURRENT_TIMESTAMP)
		ON CONFLICT (jenis_program) DO UPDATE SET
			username_email     = EXCLUDED.username_email,
			password_email     = EXCLUDED.password_email,
			isi_pesan_email    = EXCLUDED.isi_pesan_email,
			batas_input_jurnal = EXCLUDED.batas_input_jurnal,
			updated_by         = EXCLUDED.updated_by,
			updated_at         = CURRENT_TIMESTAMP
		RETURNING id, updated_at
	`
	err := db.QueryRow(
		ctx, query,
		p.JenisProgram, p.UsernameEmail, p.PasswordEmail, p.IsiPesanEmail, p.BatasInputJurnal, p.UpdatedBy,
	).Scan(&p.ID, &p.UpdatedAt)
	if err != nil {
		return fmt.Errorf("simpan pengaturan program %s: %w", p.JenisProgram, err)
	}
	return nil
}
