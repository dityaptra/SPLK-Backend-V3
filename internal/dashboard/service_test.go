package dashboard_test

import (
	"context"
	"errors"
	"testing"

	"splk-backend/internal/dashboard"
	"splk-backend/internal/database"
	"splk-backend/internal/middleware"
)

type mockRepository struct {
	getRingkasanPenggunaFn func(ctx context.Context, db database.DBTX) (dashboard.RingkasanPengguna, error)
	getRingkasanProgramFn  func(ctx context.Context, db database.DBTX) (dashboard.RingkasanProgram, error)
	getRingkasanStatusFn   func(ctx context.Context, db database.DBTX) (dashboard.RingkasanStatus, error)
	getRingkasanTempatFn   func(ctx context.Context, db database.DBTX) (dashboard.RingkasanTempat, error)
	getRingkasanKegiatanFn func(ctx context.Context, db database.DBTX) (dashboard.RingkasanKegiatan, error)
	getRingkasanNilaiFn    func(ctx context.Context, db database.DBTX) (dashboard.RingkasanNilai, error)
	getPeriodeAktifFn      func(ctx context.Context, db database.DBTX) ([]dashboard.PeriodeRingkas, error)
	getUserContextStatsFn  func(ctx context.Context, db database.DBTX, actor middleware.Actor) (dashboard.UserContextStats, error)
	getDashboardMagangFn   func(ctx context.Context, db database.DBTX) (dashboard.DashboardAdminMagangResponse, error)
}

func (m *mockRepository) GetRingkasanPengguna(ctx context.Context, db database.DBTX) (dashboard.RingkasanPengguna, error) {
	if m.getRingkasanPenggunaFn != nil {
		return m.getRingkasanPenggunaFn(ctx, db)
	}
	return dashboard.RingkasanPengguna{TotalMahasiswa: 10, TotalDosen: 2}, nil
}

func (m *mockRepository) GetRingkasanProgram(ctx context.Context, db database.DBTX) (dashboard.RingkasanProgram, error) {
	if m.getRingkasanProgramFn != nil {
		return m.getRingkasanProgramFn(ctx, db)
	}
	return dashboard.RingkasanProgram{
		TotalPendaftaran:       10,
		TotalMagang:            5,
		TotalAsistensiMengajar: 3,
		TotalKKN:               2,
	}, nil
}

func (m *mockRepository) GetRingkasanStatus(ctx context.Context, db database.DBTX) (dashboard.RingkasanStatus, error) {
	if m.getRingkasanStatusFn != nil {
		return m.getRingkasanStatusFn(ctx, db)
	}
	return dashboard.RingkasanStatus{
		TotalDiajukan: 2,
		TotalBerjalan: 7,
		TotalSelesai:  1,
		TotalDitolak:  0,
	}, nil
}

func (m *mockRepository) GetRingkasanTempat(ctx context.Context, db database.DBTX) (dashboard.RingkasanTempat, error) {
	if m.getRingkasanTempatFn != nil {
		return m.getRingkasanTempatFn(ctx, db)
	}
	return dashboard.RingkasanTempat{
		TotalTempatProgram: 8,
		TotalMitraMagang:   4,
		TotalSekolahAM:     2,
		TotalDesaKKN:       2,
	}, nil
}

func (m *mockRepository) GetRingkasanKegiatan(ctx context.Context, db database.DBTX) (dashboard.RingkasanKegiatan, error) {
	if m.getRingkasanKegiatanFn != nil {
		return m.getRingkasanKegiatanFn(ctx, db)
	}
	return dashboard.RingkasanKegiatan{
		TotalJurnalHarian:     40,
		TotalLogbookBimbingan: 15,
		TotalDokumen:          10,
		TotalPengumuman:       5,
		TotalSPD:              3,
	}, nil
}

func (m *mockRepository) GetRingkasanNilai(ctx context.Context, db database.DBTX) (dashboard.RingkasanNilai, error) {
	if m.getRingkasanNilaiFn != nil {
		return m.getRingkasanNilaiFn(ctx, db)
	}
	return dashboard.RingkasanNilai{
		TotalSudahDinilai: 4,
		TotalBelumDinilai: 6,
	}, nil
}

func (m *mockRepository) GetPeriodeAktif(ctx context.Context, db database.DBTX) ([]dashboard.PeriodeRingkas, error) {
	if m.getPeriodeAktifFn != nil {
		return m.getPeriodeAktifFn(ctx, db)
	}
	return []dashboard.PeriodeRingkas{
		{
			ID:            1,
			Nama:          "Periode Magang Gasal 2024/2025",
			JenisProgram:  "magang",
			TahunSemester: "2024/2025",
			Status:        "aktif",
		},
	}, nil
}

func (m *mockRepository) GetUserContextStats(ctx context.Context, db database.DBTX, actor middleware.Actor) (dashboard.UserContextStats, error) {
	if m.getUserContextStatsFn != nil {
		return m.getUserContextStatsFn(ctx, db, actor)
	}
	return dashboard.UserContextStats{
		PrimaryRole: "admin",
		Data: map[string]interface{}{
			"message": "admin stats",
		},
	}, nil
}

func (m *mockRepository) GetDashboardMagang(ctx context.Context, db database.DBTX) (dashboard.DashboardAdminMagangResponse, error) {
	if m.getDashboardMagangFn != nil {
		return m.getDashboardMagangFn(ctx, db)
	}
	return dashboard.DashboardAdminMagangResponse{
		TotalMahasiswa:          25,
		TempatMagang:            10,
		TempatAktif:             8,
		TotalMentor:             12,
		PenilaianSelesai:        15,
		PenilaianBelumSelesai:   10,
		BelumPunyaTempatMagang:  3,
		BelumPunyaMentor:        5,
		SedangMelaksanakanMagang: 20,
		ProgresPenilaian:        60,
		ProgresPenilaianPersen:  "60%",
		AktivitasTerbaru:        []dashboard.AktivitasRingkas{},
	}, nil
}

func TestGetDashboardStats_Success(t *testing.T) {
	mockRepo := &mockRepository{}
	svc := dashboard.NewService(mockRepo, nil)

	actor := middleware.Actor{
		UserID: 1,
		Roles:  []string{"admin"},
	}

	res, err := svc.GetDashboardStats(context.Background(), actor)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if res == nil {
		t.Fatal("expected result not nil")
	}

	if res.RingkasanPengguna.TotalMahasiswa != 10 {
		t.Errorf("expected 10 mahasiswa, got %d", res.RingkasanPengguna.TotalMahasiswa)
	}

	if res.DashboardMagang.TotalMahasiswa != 25 {
		t.Errorf("expected 25 magang mahasiswa, got %d", res.DashboardMagang.TotalMahasiswa)
	}

	if res.DashboardMagang.TempatAktif != 8 {
		t.Errorf("expected 8 tempat aktif, got %d", res.DashboardMagang.TempatAktif)
	}

	if res.DashboardMagang.ProgresPenilaianPersen != "60%" {
		t.Errorf("expected 60%% progres penilaian, got %s", res.DashboardMagang.ProgresPenilaianPersen)
	}
}

func TestGetDashboardMagang_Success(t *testing.T) {
	mockRepo := &mockRepository{}
	svc := dashboard.NewService(mockRepo, nil)

	actor := middleware.Actor{
		UserID: 1,
		Roles:  []string{"admin"},
	}

	res, err := svc.GetDashboardMagang(context.Background(), actor)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if res.BelumPunyaTempatMagang != 3 {
		t.Errorf("expected 3 belum punya tempat, got %d", res.BelumPunyaTempatMagang)
	}
	if res.BelumPunyaMentor != 5 {
		t.Errorf("expected 5 belum punya mentor, got %d", res.BelumPunyaMentor)
	}
	if res.SedangMelaksanakanMagang != 20 {
		t.Errorf("expected 20 sedang magang, got %d", res.SedangMelaksanakanMagang)
	}
}

func TestGetDashboardStats_ErrorRingkasanPengguna(t *testing.T) {
	mockRepo := &mockRepository{
		getRingkasanPenggunaFn: func(ctx context.Context, db database.DBTX) (dashboard.RingkasanPengguna, error) {
			return dashboard.RingkasanPengguna{}, errors.New("db down")
		},
	}
	svc := dashboard.NewService(mockRepo, nil)

	actor := middleware.Actor{
		UserID: 2,
		Roles:  []string{"mahasiswa"},
	}

	_, err := svc.GetDashboardStats(context.Background(), actor)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}
