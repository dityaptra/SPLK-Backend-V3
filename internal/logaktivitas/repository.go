package logaktivitas

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"splk-backend/internal/database"
	"splk-backend/internal/platform/httpx"
)

// Repository mendefinisikan operasi pembacaan data log_aktivitas.
type Repository interface {
	List(ctx context.Context, db database.DBTX, filter LogAktivitasFilter, p httpx.Pagination) ([]LogAktivitasResponse, int64, error)
	GetByID(ctx context.Context, db database.DBTX, id int) (*LogAktivitasResponse, error)
}

type pgRepository struct{}

// NewRepository membuat instance baru Repository untuk log aktivitas.
func NewRepository() Repository {
	return &pgRepository{}
}

// List mengambil daftar log aktivitas berdasarkan kriteria filter dan paginasi.
func (r *pgRepository) List(ctx context.Context, db database.DBTX, filter LogAktivitasFilter, p httpx.Pagination) ([]LogAktivitasResponse, int64, error) {
	var conditions []string
	var args []interface{}
	argIdx := 1

	if filter.IDUser != nil {
		conditions = append(conditions, fmt.Sprintf("id_user = $%d", argIdx))
		args = append(args, *filter.IDUser)
		argIdx++
	}

	if filter.Action != "" {
		conditions = append(conditions, fmt.Sprintf("action ILIKE $%d", argIdx))
		args = append(args, "%"+filter.Action+"%")
		argIdx++
	}

	if filter.Status != nil {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIdx))
		args = append(args, *filter.Status)
		argIdx++
	}

	if filter.Search != "" {
		pattern := "%" + filter.Search + "%"
		conditions = append(conditions, fmt.Sprintf("(nama_user ILIKE $%d OR action ILIKE $%d OR COALESCE(ip_user, '') ILIKE $%d)", argIdx, argIdx, argIdx))
		args = append(args, pattern)
		argIdx++
	}

	if filter.StartDate != "" {
		conditions = append(conditions, fmt.Sprintf("created_at >= $%d::timestamp", argIdx))
		args = append(args, filter.StartDate+" 00:00:00")
		argIdx++
	}

	if filter.EndDate != "" {
		conditions = append(conditions, fmt.Sprintf("created_at <= $%d::timestamp", argIdx))
		args = append(args, filter.EndDate+" 23:59:59")
		argIdx++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM log_aktivitas %s", whereClause)
	var total int64
	err := db.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("hitung total log aktivitas: %w", err)
	}

	if total == 0 {
		return []LogAktivitasResponse{}, 0, nil
	}

	selectQuery := fmt.Sprintf(`
		SELECT id, id_user, nama_user, ip_user, agent_browser, action, status, created_at
		FROM log_aktivitas
		%s
		ORDER BY created_at DESC, id DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIdx, argIdx+1)

	queryArgs := append(args, p.Limit, p.Offset())

	rows, err := db.Query(ctx, selectQuery, queryArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("query list log aktivitas: %w", err)
	}
	defer rows.Close()

	items := make([]LogAktivitasResponse, 0, p.Limit)
	for rows.Next() {
		var item LogAktivitasResponse
		err := rows.Scan(
			&item.ID,
			&item.IDUser,
			&item.NamaUser,
			&item.IPUser,
			&item.AgentBrowser,
			&item.Action,
			&item.Status,
			&item.CreatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("scan baris log aktivitas: %w", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterasi rows log aktivitas: %w", err)
	}

	return items, total, nil
}

// GetByID mengambil satu detail log aktivitas berdasarkan ID.
func (r *pgRepository) GetByID(ctx context.Context, db database.DBTX, id int) (*LogAktivitasResponse, error) {
	const query = `
		SELECT id, id_user, nama_user, ip_user, agent_browser, action, status, created_at
		FROM log_aktivitas
		WHERE id = $1
	`
	var item LogAktivitasResponse
	err := db.QueryRow(ctx, query, id).Scan(
		&item.ID,
		&item.IDUser,
		&item.NamaUser,
		&item.IPUser,
		&item.AgentBrowser,
		&item.Action,
		&item.Status,
		&item.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("query log aktivitas by id: %w", err)
	}

	return &item, nil
}
