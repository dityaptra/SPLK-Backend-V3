package tempat_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"splk-backend/internal/database"
	"splk-backend/internal/middleware"
	"splk-backend/internal/platform/httpx"
	"splk-backend/internal/tempat"
)

type mockRepo struct {
	tempatList     map[int]*tempat.TempatProgram
	pembimbingList map[int][]tempat.PembimbingLapangan
	nextTempatID   int
	nextPembID     int
}

func newMockRepo() *mockRepo {
	return &mockRepo{
		tempatList:     make(map[int]*tempat.TempatProgram),
		pembimbingList: make(map[int][]tempat.PembimbingLapangan),
		nextTempatID:   1,
		nextPembID:     1,
	}
}

func (m *mockRepo) Create(ctx context.Context, db database.DBTX, t *tempat.TempatProgram) error {
	t.ID = m.nextTempatID
	t.IsAktif = true
	m.nextTempatID++
	m.tempatList[t.ID] = t
	return nil
}

func (m *mockRepo) FindByID(ctx context.Context, db database.DBTX, id int) (*tempat.TempatProgram, error) {
	if t, ok := m.tempatList[id]; ok {
		return t, nil
	}
	return nil, nil
}

func (m *mockRepo) List(ctx context.Context, db database.DBTX, filter tempat.TempatFilter, p httpx.Pagination) ([]tempat.TempatProgram, int64, error) {
	var list []tempat.TempatProgram
	for _, t := range m.tempatList {
		list = append(list, *t)
	}
	return list, int64(len(list)), nil
}

func (m *mockRepo) Update(ctx context.Context, db database.DBTX, t *tempat.TempatProgram) error {
	m.tempatList[t.ID] = t
	return nil
}

func (m *mockRepo) SetAktif(ctx context.Context, db database.DBTX, id int, isAktif bool) error {
	if t, ok := m.tempatList[id]; ok {
		t.IsAktif = isAktif
		return nil
	}
	return nil
}

func (m *mockRepo) ListPembimbingByTempatID(ctx context.Context, db database.DBTX, tempatID int) ([]tempat.PembimbingLapangan, error) {
	return m.pembimbingList[tempatID], nil
}

func (m *mockRepo) CreatePembimbing(ctx context.Context, db database.DBTX, pl *tempat.PembimbingLapangan) error {
	pl.ID = m.nextPembID
	m.nextPembID++
	m.pembimbingList[pl.TempatProgramID] = append(m.pembimbingList[pl.TempatProgramID], *pl)
	return nil
}

func TestTempatService_Create(t *testing.T) {
	ctx := context.Background()
	repo := newMockRepo()
	svc := tempat.NewService(repo, nil)

	actorAdmin := middleware.Actor{UserID: 1, Roles: []string{"admin"}}
	actorMhs := middleware.Actor{UserID: 2, Roles: []string{"mahasiswa"}}
	actorDosen := middleware.Actor{UserID: 3, Roles: []string{"dosen"}}

	t.Run("Admin bisa menambah tempat program magang", func(t *testing.T) {
		res, err := svc.Create(ctx, actorAdmin, tempat.CreateTempatRequest{
			JenisProgram: "magang",
			Nama:         "PT Mitra Teknologi",
			Alamat:       "Jl. Gajah Mada No. 1",
		})
		require.NoError(t, err)
		assert.Equal(t, "PT Mitra Teknologi", res.Nama)
		assert.True(t, res.IsAktif)
	})

	t.Run("Mahasiswa bisa menambah tempat program magang mandiri", func(t *testing.T) {
		res, err := svc.Create(ctx, actorMhs, tempat.CreateTempatRequest{
			JenisProgram: "magang",
			Nama:         "PT Inovasi Mandiri Mahasiswa",
			Alamat:       "Jl. Merdeka No. 45",
		})
		require.NoError(t, err)
		assert.Equal(t, "PT Inovasi Mandiri Mahasiswa", res.Nama)
		assert.Equal(t, "magang", res.JenisProgram)
	})

	t.Run("Mahasiswa bisa menambah tempat magang sekaligus mendaftarkan mentor", func(t *testing.T) {
		namaMentor := "Bpk. Hendra Gunawan"
		jabatanMentor := "Head of Engineering"
		kontakMentor := "08123456789"
		res, err := svc.Create(ctx, actorMhs, tempat.CreateTempatRequest{
			JenisProgram:  "magang",
			Nama:          "PT Startup Bali Digital",
			Alamat:        "Jl. Sunset Road No. 88",
			NamaMentor:    &namaMentor,
			JabatanMentor: &jabatanMentor,
			KontakMentor:  &kontakMentor,
		})
		require.NoError(t, err)
		assert.Equal(t, "PT Startup Bali Digital", res.Nama)
		require.NotNil(t, res.Mentor)
		assert.Equal(t, "Bpk. Hendra Gunawan", res.Mentor.Nama)
		assert.Equal(t, "mentor", res.Mentor.Jenis)
		assert.Equal(t, res.ID, res.Mentor.TempatProgramID)
	})

	t.Run("Mahasiswa DITOLAK jika mencoba menambah tempat non-magang (asistensi_mengajar)", func(t *testing.T) {
		_, err := svc.Create(ctx, actorMhs, tempat.CreateTempatRequest{
			JenisProgram: "asistensi_mengajar",
			Nama:         "SMAN 1 Bali",
			Alamat:       "Jl. Veteran No. 2",
		})
		require.Error(t, err)
		appErr, ok := err.(*httpx.AppError)
		require.True(t, ok)
		assert.Equal(t, 403, appErr.HTTPStatus)
		assert.Equal(t, "AKSES_DITOLAK", appErr.Code)
	})

	t.Run("Role selain admin dan mahasiswa ditolak", func(t *testing.T) {
		_, err := svc.Create(ctx, actorDosen, tempat.CreateTempatRequest{
			JenisProgram: "magang",
			Nama:         "PT Coba",
			Alamat:       "Jl. Coba",
		})
		require.Error(t, err)
		appErr, ok := err.(*httpx.AppError)
		require.True(t, ok)
		assert.Equal(t, 403, appErr.HTTPStatus)
	})
}

func TestTempatService_CreatePembimbing(t *testing.T) {
	ctx := context.Background()
	repo := newMockRepo()
	svc := tempat.NewService(repo, nil)

	actorMhs := middleware.Actor{UserID: 2, Roles: []string{"mahasiswa"}}

	// Buat tempat magang dulu
	tempatMagang, err := svc.Create(ctx, actorMhs, tempat.CreateTempatRequest{
		JenisProgram: "magang",
		Nama:         "PT Solusi Aplikasi",
		Alamat:       "Jl. Teuku Umar No. 10",
	})
	require.NoError(t, err)

	t.Run("Mahasiswa bisa menambah mentor ke tempat magang", func(t *testing.T) {
		jabatan := "Senior UI/UX Designer"
		kontak := "081999888777"
		pl, err := svc.CreatePembimbing(ctx, actorMhs, tempatMagang.ID, tempat.CreatePembimbingRequest{
			Nama:    "I Made Mentor Baru",
			Jabatan: &jabatan,
			Kontak:  &kontak,
		})
		require.NoError(t, err)
		assert.Equal(t, "I Made Mentor Baru", pl.Nama)
		assert.Equal(t, "mentor", pl.Jenis)
		assert.Equal(t, tempatMagang.ID, pl.TempatProgramID)
	})
}
