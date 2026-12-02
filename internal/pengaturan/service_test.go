package pengaturan_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"splk-backend/internal/database"
	"splk-backend/internal/middleware"
	"splk-backend/internal/pengaturan"
	"splk-backend/internal/platform/httpx"
)

type mockRepo struct {
	data map[string]*pengaturan.PengaturanSistem
}

func newMockRepo() *mockRepo {
	return &mockRepo{data: make(map[string]*pengaturan.PengaturanSistem)}
}

func (m *mockRepo) GetByProgram(_ context.Context, _ database.DBTX, program string) (*pengaturan.PengaturanSistem, error) {
	item, ok := m.data[program]
	if !ok {
		return nil, nil
	}
	cp := *item
	return &cp, nil
}

func (m *mockRepo) Upsert(_ context.Context, _ database.DBTX, p *pengaturan.PengaturanSistem) error {
	p.ID = 1
	p.UpdatedAt = time.Now()
	cp := *p
	m.data[p.JenisProgram] = &cp
	return nil
}

func TestGetPengaturan_AksesDanDefault(t *testing.T) {
	repo := newMockRepo()
	svc := pengaturan.NewService(repo, nil)
	ctx := context.Background()

	t.Run("Mahasiswa ditolak (403)", func(t *testing.T) {
		mhs := middleware.Actor{UserID: 5, Roles: []string{"mahasiswa"}}
		_, err := svc.GetPengaturan(ctx, mhs, "magang")
		require.Error(t, err)
		var appErr *httpx.AppError
		require.True(t, errors.As(err, &appErr))
		assert.Equal(t, "AKSES_DITOLAK", appErr.Code)
	})

	t.Run("PIC/Pegawai diizinkan mengambil default", func(t *testing.T) {
		pic := middleware.Actor{UserID: 2, Roles: []string{"pegawai"}}
		res, err := svc.GetPengaturan(ctx, pic, "magang")
		require.NoError(t, err)
		assert.Equal(t, "magang", res.JenisProgram)
		assert.Equal(t, "Harian", res.BatasInputJurnal)
	})
}

func TestUpdatePengaturan_PreservePasswordDanValidasi(t *testing.T) {
	repo := newMockRepo()
	svc := pengaturan.NewService(repo, nil)
	ctx := context.Background()
	admin := middleware.Actor{UserID: 1, Roles: []string{"admin"}}

	t.Run("Simpan awal dengan password email", func(t *testing.T) {
		res, err := svc.UpdatePengaturan(ctx, admin, "magang", pengaturan.UpdatePengaturanRequest{
			UsernameEmail:    "noreply.magang@undiksha.ac.id",
			PasswordEmail:    "secret-smtp-pass",
			IsiPesanEmail:    "Halo {nama_supervisor}",
			BatasInputJurnal: "Mingguan",
		})
		require.NoError(t, err)
		assert.True(t, res.HasPasswordEmail)
		assert.Equal(t, "Mingguan", res.BatasInputJurnal)
	})

	t.Run("Update tanpa password mempertahankan password lama", func(t *testing.T) {
		res, err := svc.UpdatePengaturan(ctx, admin, "magang", pengaturan.UpdatePengaturanRequest{
			UsernameEmail:    "noreply.magang@undiksha.ac.id",
			PasswordEmail:    "",
			IsiPesanEmail:    "Template baru",
			BatasInputJurnal: "Bulanan",
		})
		require.NoError(t, err)
		assert.True(t, res.HasPasswordEmail)
		assert.Equal(t, "secret-smtp-pass", repo.data["magang"].PasswordEmail)
	})

	t.Run("Batas input jurnal tidak valid ditolak", func(t *testing.T) {
		_, err := svc.UpdatePengaturan(ctx, admin, "magang", pengaturan.UpdatePengaturanRequest{
			UsernameEmail:    "noreply.magang@undiksha.ac.id",
			IsiPesanEmail:    "Template",
			BatasInputJurnal: "Tahunan",
		})
		require.Error(t, err)
		var appErr *httpx.AppError
		require.True(t, errors.As(err, &appErr))
		assert.Equal(t, "BATAS_JURNAL_TIDAK_VALID", appErr.Code)
	})
}
