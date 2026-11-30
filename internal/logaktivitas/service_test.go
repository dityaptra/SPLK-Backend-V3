package logaktivitas_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"splk-backend/internal/database"
	"splk-backend/internal/logaktivitas"
	"splk-backend/internal/middleware"
	"splk-backend/internal/platform/httpx"
)

type mockRepository struct {
	listFn    func(ctx context.Context, db database.DBTX, filter logaktivitas.LogAktivitasFilter, p httpx.Pagination) ([]logaktivitas.LogAktivitasResponse, int64, error)
	getByIDFn func(ctx context.Context, db database.DBTX, id int) (*logaktivitas.LogAktivitasResponse, error)
}

func (m *mockRepository) List(ctx context.Context, db database.DBTX, filter logaktivitas.LogAktivitasFilter, p httpx.Pagination) ([]logaktivitas.LogAktivitasResponse, int64, error) {
	if m.listFn != nil {
		return m.listFn(ctx, db, filter, p)
	}
	return []logaktivitas.LogAktivitasResponse{}, 0, nil
}

func (m *mockRepository) GetByID(ctx context.Context, db database.DBTX, id int) (*logaktivitas.LogAktivitasResponse, error) {
	if m.getByIDFn != nil {
		return m.getByIDFn(ctx, db, id)
	}
	return nil, nil
}

func TestListLogs_AdminCanViewAll(t *testing.T) {
	var capturedFilter logaktivitas.LogAktivitasFilter

	mockRepo := &mockRepository{
		listFn: func(ctx context.Context, db database.DBTX, filter logaktivitas.LogAktivitasFilter, p httpx.Pagination) ([]logaktivitas.LogAktivitasResponse, int64, error) {
			capturedFilter = filter
			return []logaktivitas.LogAktivitasResponse{
				{
					ID:        1,
					IDUser:    10,
					NamaUser:  "User 10",
					Action:    "login",
					Status:    true,
					CreatedAt: time.Now(),
				},
				{
					ID:        2,
					IDUser:    20,
					NamaUser:  "User 20",
					Action:    "logout",
					Status:    true,
					CreatedAt: time.Now(),
				},
			}, 2, nil
		},
	}

	svc := logaktivitas.NewService(mockRepo, nil)
	adminActor := middleware.Actor{UserID: 1, Roles: []string{"admin"}}

	items, meta, err := svc.ListLogs(context.Background(), adminActor, logaktivitas.LogAktivitasFilter{}, httpx.Pagination{Page: 1, Limit: 10})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(items) != 2 {
		t.Errorf("expected 2 items, got %d", len(items))
	}

	if meta.Total != 2 {
		t.Errorf("expected total 2, got %d", meta.Total)
	}

	if capturedFilter.IDUser != nil {
		t.Errorf("expected IDUser filter nil for admin, got %v", *capturedFilter.IDUser)
	}
}

func TestListLogs_MahasiswaLockedToSelf(t *testing.T) {
	var capturedFilter logaktivitas.LogAktivitasFilter

	mockRepo := &mockRepository{
		listFn: func(ctx context.Context, db database.DBTX, filter logaktivitas.LogAktivitasFilter, p httpx.Pagination) ([]logaktivitas.LogAktivitasResponse, int64, error) {
			capturedFilter = filter
			return []logaktivitas.LogAktivitasResponse{
				{
					ID:        1,
					IDUser:    99,
					NamaUser:  "Mahasiswa 99",
					Action:    "isi_jurnal",
					Status:    true,
					CreatedAt: time.Now(),
				},
			}, 1, nil
		},
	}

	svc := logaktivitas.NewService(mockRepo, nil)
	mhsActor := middleware.Actor{UserID: 99, Roles: []string{"mahasiswa"}}

	otherID := 12
	items, _, err := svc.ListLogs(context.Background(), mhsActor, logaktivitas.LogAktivitasFilter{IDUser: &otherID}, httpx.Pagination{Page: 1, Limit: 10})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(items) != 1 {
		t.Errorf("expected 1 item, got %d", len(items))
	}

	// Filter should be forcibly overwritten to actor.UserID (99)
	if capturedFilter.IDUser == nil || *capturedFilter.IDUser != 99 {
		t.Errorf("expected IDUser filter locked to 99, got %v", capturedFilter.IDUser)
	}
}

func TestGetLogByID_SuccessAdmin(t *testing.T) {
	mockRepo := &mockRepository{
		getByIDFn: func(ctx context.Context, db database.DBTX, id int) (*logaktivitas.LogAktivitasResponse, error) {
			return &logaktivitas.LogAktivitasResponse{
				ID:       1,
				IDUser:   50,
				NamaUser: "User 50",
				Action:   "login",
			}, nil
		},
	}

	svc := logaktivitas.NewService(mockRepo, nil)
	adminActor := middleware.Actor{UserID: 1, Roles: []string{"admin"}}

	item, err := svc.GetLogByID(context.Background(), adminActor, 1)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if item == nil || item.ID != 1 {
		t.Errorf("expected item id 1, got %v", item)
	}
}

func TestGetLogByID_ForbiddenForOtherUser(t *testing.T) {
	mockRepo := &mockRepository{
		getByIDFn: func(ctx context.Context, db database.DBTX, id int) (*logaktivitas.LogAktivitasResponse, error) {
			return &logaktivitas.LogAktivitasResponse{
				ID:       1,
				IDUser:   50, // belongs to user 50
				NamaUser: "User 50",
				Action:   "login",
			}, nil
		},
	}

	svc := logaktivitas.NewService(mockRepo, nil)
	mhsActor := middleware.Actor{UserID: 99, Roles: []string{"mahasiswa"}} // user 99

	_, err := svc.GetLogByID(context.Background(), mhsActor, 1)
	if err == nil {
		t.Fatal("expected forbidden error, got nil")
	}

	var appErr *httpx.AppError
	if errors.As(err, &appErr) {
		if appErr.Code != "FORBIDDEN" {
			t.Errorf("expected code FORBIDDEN, got %s", appErr.Code)
		}
	} else {
		t.Errorf("expected AppError, got %T", err)
	}
}

func TestGetLogByID_NotFound(t *testing.T) {
	mockRepo := &mockRepository{
		getByIDFn: func(ctx context.Context, db database.DBTX, id int) (*logaktivitas.LogAktivitasResponse, error) {
			return nil, nil
		},
	}

	svc := logaktivitas.NewService(mockRepo, nil)
	adminActor := middleware.Actor{UserID: 1, Roles: []string{"admin"}}

	_, err := svc.GetLogByID(context.Background(), adminActor, 999)
	if err == nil {
		t.Fatal("expected not found error, got nil")
	}

	var appErr *httpx.AppError
	if errors.As(err, &appErr) {
		if appErr.Code != "LOG_NOT_FOUND" {
			t.Errorf("expected code LOG_NOT_FOUND, got %s", appErr.Code)
		}
	} else {
		t.Errorf("expected AppError, got %T", err)
	}
}
