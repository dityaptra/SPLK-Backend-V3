package pengumuman_test

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"splk-backend/internal/database"
	"splk-backend/internal/middleware"
	"splk-backend/internal/pengumuman"
	"splk-backend/internal/platform/httpx"
)

type mockPengumumanRepo struct {
	items  map[int]*pengumuman.Pengumuman
	nextID int
}

func newMockPengumumanRepo() *mockPengumumanRepo {
	return &mockPengumumanRepo{
		items:  make(map[int]*pengumuman.Pengumuman),
		nextID: 1,
	}
}

func (m *mockPengumumanRepo) Create(ctx context.Context, db database.DBTX, p *pengumuman.Pengumuman) error {
	p.ID = m.nextID
	m.nextID++
	if p.TanggalTerbit.IsZero() {
		p.TanggalTerbit = time.Now()
	}
	if p.Status == "" {
		p.Status = "draft"
	}
	cp := *p
	m.items[p.ID] = &cp
	return nil
}

func (m *mockPengumumanRepo) Update(ctx context.Context, db database.DBTX, p *pengumuman.Pengumuman) error {
	existing, ok := m.items[p.ID]
	if !ok {
		return pgx.ErrNoRows
	}
	existing.Judul = p.Judul
	existing.Isi = p.Isi
	existing.Status = p.Status
	if p.LampiranURL != nil {
		existing.LampiranURL = p.LampiranURL
	}
	if p.LampiranNama != nil {
		existing.LampiranNama = p.LampiranNama
	}
	existing.TargetRole = p.TargetRole
	return nil
}

func (m *mockPengumumanRepo) UpdateLampiran(ctx context.Context, db database.DBTX, id int, url, nama *string) error {
	existing, ok := m.items[id]
	if !ok {
		return pgx.ErrNoRows
	}
	existing.LampiranURL = url
	existing.LampiranNama = nama
	return nil
}

func (m *mockPengumumanRepo) Delete(ctx context.Context, db database.DBTX, id int) error {
	if _, ok := m.items[id]; !ok {
		return pgx.ErrNoRows
	}
	delete(m.items, id)
	return nil
}

func (m *mockPengumumanRepo) FindByID(ctx context.Context, db database.DBTX, id int) (*pengumuman.PengumumanDetail, error) {
	p, ok := m.items[id]
	if !ok {
		return nil, nil
	}
	username := "admin_tester"
	return &pengumuman.PengumumanDetail{
		ID:            p.ID,
		Judul:         p.Judul,
		Isi:           p.Isi,
		Status:        p.Status,
		LampiranURL:   p.LampiranURL,
		LampiranNama:  p.LampiranNama,
		DibuatOleh:    p.DibuatOleh,
		NamaPembuat:   &username,
		TanggalTerbit: p.TanggalTerbit,
		TargetRole:    p.TargetRole,
	}, nil
}

func (m *mockPengumumanRepo) ListAdmin(ctx context.Context, db database.DBTX, filter pengumuman.PengumumanFilter, p httpx.Pagination) ([]pengumuman.PengumumanDetail, int64, error) {
	var list []pengumuman.PengumumanDetail
	for _, item := range m.items {
		if filter.Status != "" && item.Status != filter.Status {
			continue
		}
		if filter.TargetRole != "" && (item.TargetRole == nil || *item.TargetRole != filter.TargetRole) {
			continue
		}
		if filter.Search != "" && !strings.Contains(item.Judul, filter.Search) && !strings.Contains(item.Isi, filter.Search) {
			continue
		}
		username := "admin_tester"
		list = append(list, pengumuman.PengumumanDetail{
			ID:            item.ID,
			Judul:         item.Judul,
			Isi:           item.Isi,
			Status:        item.Status,
			LampiranURL:   item.LampiranURL,
			LampiranNama:  item.LampiranNama,
			DibuatOleh:    item.DibuatOleh,
			NamaPembuat:   &username,
			TanggalTerbit: item.TanggalTerbit,
			TargetRole:    item.TargetRole,
		})
	}
	return list, int64(len(list)), nil
}

func (m *mockPengumumanRepo) ListForRoles(ctx context.Context, db database.DBTX, roles []string, filter pengumuman.PengumumanFilter, p httpx.Pagination) ([]pengumuman.PengumumanDetail, int64, error) {
	var list []pengumuman.PengumumanDetail
	for _, item := range m.items {
		// Non-admin hanya melihat status publish
		if item.Status != "publish" {
			continue
		}

		// Target role filter
		if item.TargetRole != nil && *item.TargetRole != "" {
			matched := false
			for _, r := range roles {
				if r == *item.TargetRole {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
		}

		if filter.Search != "" && !strings.Contains(item.Judul, filter.Search) && !strings.Contains(item.Isi, filter.Search) {
			continue
		}

		username := "admin_tester"
		list = append(list, pengumuman.PengumumanDetail{
			ID:            item.ID,
			Judul:         item.Judul,
			Isi:           item.Isi,
			Status:        item.Status,
			LampiranURL:   item.LampiranURL,
			LampiranNama:  item.LampiranNama,
			DibuatOleh:    item.DibuatOleh,
			NamaPembuat:   &username,
			TanggalTerbit: item.TanggalTerbit,
			TargetRole:    item.TargetRole,
		})
	}
	return list, int64(len(list)), nil
}

type mockActivityLogger struct{}

func (m *mockActivityLogger) Log(ctx context.Context, userID int, action string, status bool, ip, userAgent string) error {
	return nil
}

type mockStorage struct {
	files map[string][]byte
}

func newMockStorage() *mockStorage {
	return &mockStorage{files: make(map[string][]byte)}
}

func (m *mockStorage) Save(ctx context.Context, relPath string, r io.Reader) (int64, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return 0, err
	}
	m.files[relPath] = data
	return int64(len(data)), nil
}

func (m *mockStorage) Open(ctx context.Context, relPath string) (io.ReadCloser, error) {
	data, ok := m.files[relPath]
	if !ok {
		return nil, pgx.ErrNoRows
	}
	return io.NopCloser(bytes.NewReader(data)), nil
}

func (m *mockStorage) Delete(ctx context.Context, relPath string) error {
	delete(m.files, relPath)
	return nil
}

func TestPengumumanService(t *testing.T) {
	ctx := context.Background()
	repo := newMockPengumumanRepo()
	logger := &mockActivityLogger{}
	st := newMockStorage()
	svc := pengumuman.NewService(repo, nil, st, logger, nil)

	adminActor := middleware.Actor{UserID: 1, Roles: []string{"admin"}}
	pegawaiActor := middleware.Actor{UserID: 4, Roles: []string{"pegawai"}}
	mhsActor := middleware.Actor{UserID: 2, Roles: []string{"mahasiswa"}}
	dosenActor := middleware.Actor{UserID: 3, Roles: []string{"dosen"}}

	t.Run("CreatePengumuman - Akses Ditolak untuk Mahasiswa", func(t *testing.T) {
		req := pengumuman.CreatePengumumanRequest{
			Judul: "Pengumuman 1",
			Isi:   "Isi pengumuman",
		}
		_, err := svc.CreatePengumuman(ctx, mhsActor, req, "127.0.0.1", "agent")
		require.Error(t, err)
		var appErr *httpx.AppError
		assert.ErrorAs(t, err, &appErr)
		assert.Equal(t, "HAK_AKSES_DITOLAK", appErr.Code)
	})

	t.Run("CreatePengumuman - Sukses oleh Operator/Pegawai (status default draft)", func(t *testing.T) {
		req := pengumuman.CreatePengumumanRequest{
			Judul:  "Pengumuman Draft Operator",
			Isi:    "Draft isi pengumuman oleh operator magang.",
			Status: "draf",
		}
		resp, err := svc.CreatePengumuman(ctx, pegawaiActor, req, "127.0.0.1", "agent")
		require.NoError(t, err)
		assert.Equal(t, "Pengumuman Draft Operator", resp.Judul)
		assert.Equal(t, "draft", resp.Status)
		assert.Nil(t, resp.TargetRole)
	})

	t.Run("CreatePengumuman - Sukses oleh Admin untuk Publik (publish)", func(t *testing.T) {
		req := pengumuman.CreatePengumumanRequest{
			Judul:  "Pengumuman Publik Terbit",
			Isi:    "Semua pengguna dapat melihat pengumuman ini.",
			Status: "publish",
		}
		resp, err := svc.CreatePengumuman(ctx, adminActor, req, "127.0.0.1", "agent")
		require.NoError(t, err)
		assert.Equal(t, "Pengumuman Publik Terbit", resp.Judul)
		assert.Equal(t, "publish", resp.Status)
		assert.Nil(t, resp.TargetRole)
	})

	t.Run("CreatePengumuman - Sukses oleh Admin untuk Role Mahasiswa", func(t *testing.T) {
		roleMhs := "mahasiswa"
		req := pengumuman.CreatePengumumanRequest{
			Judul:      "Pengumuman Khusus Mahasiswa",
			Isi:        "Batas akhir pengumpulan proposal.",
			Status:     "publish",
			TargetRole: &roleMhs,
		}
		resp, err := svc.CreatePengumuman(ctx, adminActor, req, "127.0.0.1", "agent")
		require.NoError(t, err)
		assert.Equal(t, "Pengumuman Khusus Mahasiswa", resp.Judul)
		require.NotNil(t, resp.TargetRole)
		assert.Equal(t, "mahasiswa", *resp.TargetRole)
	})

	t.Run("UploadLampiran & DownloadLampiran - Sukses", func(t *testing.T) {
		req := pengumuman.CreatePengumumanRequest{
			Judul:  "Pengumuman Berkas",
			Isi:    "Lampiran panduan magang.",
			Status: "publish",
		}
		created, err := svc.CreatePengumuman(ctx, adminActor, req, "127.0.0.1", "agent")
		require.NoError(t, err)

		content := []byte("%PDF-1.4 dummy pdf content")
		reader := bytes.NewReader(content)
		uploaded, err := svc.UploadLampiran(ctx, adminActor, created.ID, "panduan.pdf", int64(len(content)), reader, "127.0.0.1", "agent")
		require.NoError(t, err)
		assert.NotNil(t, uploaded.LampiranURL)
		assert.Equal(t, "panduan.pdf", *uploaded.LampiranNama)

		// Download lampiran
		rc, detail, err := svc.DownloadLampiran(ctx, mhsActor, created.ID)
		require.NoError(t, err)
		defer rc.Close()
		downloadedBytes, err := io.ReadAll(rc)
		require.NoError(t, err)
		assert.Equal(t, content, downloadedBytes)
		assert.Equal(t, "panduan.pdf", *detail.LampiranNama)
	})

	t.Run("ListPengumumanUser - Mahasiswa Hanya Melihat Pengumuman Publish", func(t *testing.T) {
		list, meta, err := svc.ListPengumumanUser(ctx, mhsActor, pengumuman.PengumumanFilter{}, httpx.Pagination{Page: 1, Limit: 20})
		require.NoError(t, err)
		assert.True(t, meta.Total >= 2)
		for _, item := range list {
			assert.Equal(t, "publish", item.Status)
		}
	})

	t.Run("ListPengumumanUser - Dosen Tidak Melihat Pengumuman Khusus Mahasiswa", func(t *testing.T) {
		list, _, err := svc.ListPengumumanUser(ctx, dosenActor, pengumuman.PengumumanFilter{}, httpx.Pagination{Page: 1, Limit: 20})
		require.NoError(t, err)
		for _, item := range list {
			if item.TargetRole != nil {
				assert.NotEqual(t, "mahasiswa", *item.TargetRole)
			}
		}
	})

	t.Run("UpdatePengumuman - Sukses Mengubah Judul dan Status", func(t *testing.T) {
		req := pengumuman.UpdatePengumumanRequest{
			Judul:  "Pengumuman Publik Terbit (Updated)",
			Isi:    "Isi diperbarui.",
			Status: "publish",
		}
		updated, err := svc.UpdatePengumuman(ctx, adminActor, 2, req, "127.0.0.1", "agent")
		require.NoError(t, err)
		assert.Equal(t, "Pengumuman Publik Terbit (Updated)", updated.Judul)
		assert.Equal(t, "publish", updated.Status)
	})

	t.Run("DeletePengumuman - Sukses oleh Admin", func(t *testing.T) {
		err := svc.DeletePengumuman(ctx, adminActor, 1, "127.0.0.1", "agent")
		require.NoError(t, err)

		_, err = svc.GetPengumumanByID(ctx, adminActor, 1)
		require.Error(t, err)
	})
}
