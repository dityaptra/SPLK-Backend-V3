package dashboard

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"splk-backend/internal/database"
	"splk-backend/internal/middleware"
)

// Repository mendefinisikan operasi query database untuk modul dashboard.
type Repository interface {
	GetRingkasanPengguna(ctx context.Context, db database.DBTX) (RingkasanPengguna, error)
	GetRingkasanProgram(ctx context.Context, db database.DBTX) (RingkasanProgram, error)
	GetRingkasanStatus(ctx context.Context, db database.DBTX) (RingkasanStatus, error)
	GetRingkasanTempat(ctx context.Context, db database.DBTX) (RingkasanTempat, error)
	GetRingkasanKegiatan(ctx context.Context, db database.DBTX) (RingkasanKegiatan, error)
	GetRingkasanNilai(ctx context.Context, db database.DBTX) (RingkasanNilai, error)
	GetPeriodeAktif(ctx context.Context, db database.DBTX) ([]PeriodeRingkas, error)
	GetUserContextStats(ctx context.Context, db database.DBTX, actor middleware.Actor) (UserContextStats, error)
	GetDashboardMagang(ctx context.Context, db database.DBTX) (DashboardAdminMagangResponse, error)
}

type pgRepository struct{}

// NewRepository membuat instance baru Repository untuk dashboard.
func NewRepository() Repository {
	return &pgRepository{}
}

func (r *pgRepository) GetRingkasanPengguna(ctx context.Context, db database.DBTX) (RingkasanPengguna, error) {
	const query = `
		SELECT
			(SELECT COUNT(*) FROM mahasiswa) AS total_mahasiswa,
			(SELECT COUNT(*) FROM dosen) AS total_dosen,
			(SELECT COUNT(*) FROM pembimbing_lapangan) AS total_lapangan,
			(SELECT COUNT(*) FROM pegawai) AS total_pegawai,
			(SELECT COUNT(*) FROM admin) AS total_admin
	`
	var res RingkasanPengguna
	err := db.QueryRow(ctx, query).Scan(
		&res.TotalMahasiswa,
		&res.TotalDosen,
		&res.TotalPembimbingLapangan,
		&res.TotalPegawai,
		&res.TotalAdmin,
	)
	if err != nil {
		return res, fmt.Errorf("query ringkasan pengguna: %w", err)
	}
	return res, nil
}

func (r *pgRepository) GetRingkasanProgram(ctx context.Context, db database.DBTX) (RingkasanProgram, error) {
	const query = `
		SELECT
			COUNT(*) AS total_pendaftaran,
			COUNT(*) FILTER (WHERE jenis_program = 'magang') AS total_magang,
			COUNT(*) FILTER (WHERE jenis_program = 'asistensi_mengajar') AS total_am,
			COUNT(*) FILTER (WHERE jenis_program = 'kkn') AS total_kkn
		FROM peserta_program
	`
	var res RingkasanProgram
	err := db.QueryRow(ctx, query).Scan(
		&res.TotalPendaftaran,
		&res.TotalMagang,
		&res.TotalAsistensiMengajar,
		&res.TotalKKN,
	)
	if err != nil {
		return res, fmt.Errorf("query ringkasan program: %w", err)
	}
	return res, nil
}

func (r *pgRepository) GetRingkasanStatus(ctx context.Context, db database.DBTX) (RingkasanStatus, error) {
	const query = `
		SELECT
			COUNT(*) FILTER (WHERE status = 'diajukan') AS total_diajukan,
			COUNT(*) FILTER (WHERE status = 'berjalan') AS total_berjalan,
			COUNT(*) FILTER (WHERE status = 'selesai') AS total_selesai,
			COUNT(*) FILTER (WHERE status = 'ditolak') AS total_ditolak
		FROM peserta_program
	`
	var res RingkasanStatus
	err := db.QueryRow(ctx, query).Scan(
		&res.TotalDiajukan,
		&res.TotalBerjalan,
		&res.TotalSelesai,
		&res.TotalDitolak,
	)
	if err != nil {
		return res, fmt.Errorf("query ringkasan status: %w", err)
	}
	return res, nil
}

func (r *pgRepository) GetRingkasanTempat(ctx context.Context, db database.DBTX) (RingkasanTempat, error) {
	const query = `
		SELECT
			COUNT(*) AS total_tempat,
			COUNT(*) FILTER (WHERE jenis_program = 'magang') AS total_magang,
			COUNT(*) FILTER (WHERE jenis_program = 'asistensi_mengajar') AS total_am,
			COUNT(*) FILTER (WHERE jenis_program = 'kkn') AS total_kkn
		FROM tempat_program
		WHERE is_aktif = true
	`
	var res RingkasanTempat
	err := db.QueryRow(ctx, query).Scan(
		&res.TotalTempatProgram,
		&res.TotalMitraMagang,
		&res.TotalSekolahAM,
		&res.TotalDesaKKN,
	)
	if err != nil {
		return res, fmt.Errorf("query ringkasan tempat: %w", err)
	}
	return res, nil
}

func (r *pgRepository) GetRingkasanKegiatan(ctx context.Context, db database.DBTX) (RingkasanKegiatan, error) {
	const query = `
		SELECT
			(SELECT COUNT(*) FROM jurnal_harian) AS total_jurnal,
			(SELECT COUNT(*) FROM logbook_bimbingan) AS total_logbook,
			(SELECT COUNT(*) FROM dokumen) AS total_dokumen,
			(SELECT COUNT(*) FROM pengumuman) AS total_pengumuman,
			(SELECT COUNT(*) FROM surat_perjalanan_dinas) AS total_spd
	`
	var res RingkasanKegiatan
	err := db.QueryRow(ctx, query).Scan(
		&res.TotalJurnalHarian,
		&res.TotalLogbookBimbingan,
		&res.TotalDokumen,
		&res.TotalPengumuman,
		&res.TotalSPD,
	)
	if err != nil {
		return res, fmt.Errorf("query ringkasan kegiatan: %w", err)
	}
	return res, nil
}

func (r *pgRepository) GetRingkasanNilai(ctx context.Context, db database.DBTX) (RingkasanNilai, error) {
	const query = `
		SELECT
			COUNT(*) FILTER (WHERE nilai_akhir IS NOT NULL) AS total_sudah_dinilai,
			COUNT(*) FILTER (WHERE nilai_akhir IS NULL AND status = 'selesai') AS total_belum_dinilai
		FROM peserta_program
	`
	var res RingkasanNilai
	err := db.QueryRow(ctx, query).Scan(
		&res.TotalSudahDinilai,
		&res.TotalBelumDinilai,
	)
	if err != nil {
		return res, fmt.Errorf("query ringkasan nilai: %w", err)
	}
	return res, nil
}

func (r *pgRepository) GetPeriodeAktif(ctx context.Context, db database.DBTX) ([]PeriodeRingkas, error) {
	const query = `
		SELECT id, nama, jenis_program, tahun_semester, status
		FROM periode
		WHERE status = 'aktif'
		ORDER BY id DESC
	`
	rows, err := db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query periode aktif: %w", err)
	}
	defer rows.Close()

	var list []PeriodeRingkas
	for rows.Next() {
		var p PeriodeRingkas
		if err := rows.Scan(&p.ID, &p.Nama, &p.JenisProgram, &p.TahunSemester, &p.Status); err != nil {
			return nil, fmt.Errorf("scan periode aktif: %w", err)
		}
		list = append(list, p)
	}
	if list == nil {
		list = []PeriodeRingkas{}
	}
	return list, nil
}

func (r *pgRepository) GetUserContextStats(ctx context.Context, db database.DBTX, actor middleware.Actor) (UserContextStats, error) {
	stats := UserContextStats{
		Data: make(map[string]interface{}),
	}

	if actor.HasRole("admin") {
		stats.PrimaryRole = "admin"
		var diajukan, periodeAktif, spdAktif int
		_ = db.QueryRow(ctx, "SELECT COUNT(*) FROM peserta_program WHERE status = 'diajukan'").Scan(&diajukan)
		_ = db.QueryRow(ctx, "SELECT COUNT(*) FROM periode WHERE status = 'aktif'").Scan(&periodeAktif)
		_ = db.QueryRow(ctx, "SELECT COUNT(*) FROM surat_perjalanan_dinas WHERE status = 'diajukan'").Scan(&spdAktif)
		stats.Data["pendaftaran_menunggu_verifikasi"] = diajukan
		stats.Data["periode_aktif"] = periodeAktif
		stats.Data["spd_menunggu_proses"] = spdAktif
		return stats, nil
	}

	if actor.HasRole("pegawai") {
		stats.PrimaryRole = "pegawai"
		var diajukan, spdCount int
		_ = db.QueryRow(ctx, "SELECT COUNT(*) FROM peserta_program WHERE status = 'diajukan'").Scan(&diajukan)
		_ = db.QueryRow(ctx, "SELECT COUNT(*) FROM surat_perjalanan_dinas").Scan(&spdCount)
		stats.Data["pendaftaran_menunggu_verifikasi"] = diajukan
		stats.Data["total_spd_dikelola"] = spdCount
		return stats, nil
	}

	if actor.HasRole("mahasiswa") {
		stats.PrimaryRole = "mahasiswa"
		var mhsID int
		err := db.QueryRow(ctx, "SELECT id FROM mahasiswa WHERE id_user = $1", actor.UserID).Scan(&mhsID)
		if err != nil {
			if err == pgx.ErrNoRows {
				stats.Data["status"] = "profil_belum_lengkap"
				return stats, nil
			}
			return stats, fmt.Errorf("cari mahasiswa: %w", err)
		}

		var totalDaftar, totalJurnal, totalDokumen int
		_ = db.QueryRow(ctx, "SELECT COUNT(*) FROM peserta_program WHERE id_mahasiswa = $1", mhsID).Scan(&totalDaftar)
		_ = db.QueryRow(ctx, `
			SELECT COUNT(*) FROM jurnal_harian j
			JOIN peserta_program p ON j.id_peserta_program = p.id
			WHERE p.id_mahasiswa = $1
		`, mhsID).Scan(&totalJurnal)
		_ = db.QueryRow(ctx, `
			SELECT COUNT(*) FROM dokumen d
			JOIN peserta_program p ON d.id_peserta_program = p.id
			WHERE p.id_mahasiswa = $1
		`, mhsID).Scan(&totalDokumen)

		stats.Data["total_pendaftaran"] = totalDaftar
		stats.Data["total_jurnal_saya"] = totalJurnal
		stats.Data["total_dokumen_saya"] = totalDokumen

		// Ambil status pendaftaran terbaru
		var idPeserta int
		var status, jenisProgram string
		var nilaiAkhir *float64
		err = db.QueryRow(ctx, `
			SELECT id, status, jenis_program, nilai_akhir 
			FROM peserta_program 
			WHERE id_mahasiswa = $1 
			ORDER BY id DESC LIMIT 1
		`, mhsID).Scan(&idPeserta, &status, &jenisProgram, &nilaiAkhir)
		if err == nil {
			stats.Data["pendaftaran_terbaru"] = map[string]interface{}{
				"id_peserta":    idPeserta,
				"status":        status,
				"jenis_program": jenisProgram,
				"nilai_akhir":   nilaiAkhir,
			}
		}
		return stats, nil
	}

	if actor.HasRole("dosen") {
		stats.PrimaryRole = "dosen"
		var dosenID int
		err := db.QueryRow(ctx, "SELECT id FROM dosen WHERE id_user = $1", actor.UserID).Scan(&dosenID)
		if err != nil {
			if err == pgx.ErrNoRows {
				stats.Data["status"] = "profil_belum_lengkap"
				return stats, nil
			}
			return stats, fmt.Errorf("cari dosen: %w", err)
		}

		var totalBimbingan, totalUji, totalLogbook, belumDinilai int
		_ = db.QueryRow(ctx, "SELECT COUNT(*) FROM peserta_program WHERE id_dosen_pembimbing = $1", dosenID).Scan(&totalBimbingan)
		_ = db.QueryRow(ctx, "SELECT COUNT(*) FROM peserta_program WHERE id_dosen_penguji = $1", dosenID).Scan(&totalUji)
		_ = db.QueryRow(ctx, "SELECT COUNT(*) FROM logbook_bimbingan WHERE id_dosen = $1", dosenID).Scan(&totalLogbook)
		_ = db.QueryRow(ctx, "SELECT COUNT(*) FROM peserta_program WHERE (id_dosen_pembimbing = $1 OR id_dosen_penguji = $1) AND status = 'selesai' AND nilai_akhir IS NULL", dosenID).Scan(&belumDinilai)

		stats.Data["total_mahasiswa_bimbingan"] = totalBimbingan
		stats.Data["total_mahasiswa_diuji"] = totalUji
		stats.Data["total_logbook_diisi"] = totalLogbook
		stats.Data["mahasiswa_belum_dinilai"] = belumDinilai
		return stats, nil
	}

	if actor.HasRole("pembimbing_lapangan") {
		stats.PrimaryRole = "pembimbing_lapangan"
		var plID int
		err := db.QueryRow(ctx, "SELECT id FROM pembimbing_lapangan WHERE id_user = $1", actor.UserID).Scan(&plID)
		if err != nil {
			if err == pgx.ErrNoRows {
				stats.Data["status"] = "profil_belum_lengkap"
				return stats, nil
			}
			return stats, fmt.Errorf("cari pembimbing lapangan: %w", err)
		}

		var totalDampingan, belumDinilai int
		_ = db.QueryRow(ctx, "SELECT COUNT(*) FROM peserta_program WHERE id_pembimbing_lapangan = $1", plID).Scan(&totalDampingan)
		_ = db.QueryRow(ctx, "SELECT COUNT(*) FROM peserta_program WHERE id_pembimbing_lapangan = $1 AND status = 'selesai' AND nilai_akhir IS NULL", plID).Scan(&belumDinilai)

		stats.Data["total_mahasiswa_didampingi"] = totalDampingan
		stats.Data["mahasiswa_belum_dinilai"] = belumDinilai
		return stats, nil
	}

	stats.PrimaryRole = "user"
	return stats, nil
}

func (r *pgRepository) GetDashboardMagang(ctx context.Context, db database.DBTX) (DashboardAdminMagangResponse, error) {
	const query = `
		SELECT
			COALESCE((SELECT COUNT(*) FROM peserta_program WHERE jenis_program = 'magang'), 0) AS total_mahasiswa,
			COALESCE((SELECT COUNT(*) FROM tempat_program WHERE jenis_program = 'magang'), 0) AS tempat_magang,
			COALESCE((SELECT COUNT(*) FROM tempat_program WHERE jenis_program = 'magang' AND is_aktif = true), 0) AS tempat_aktif,
			COALESCE((
				SELECT COUNT(pl.id)
				FROM pembimbing_lapangan pl
				JOIN tempat_program tp ON pl.id_tempat_program = tp.id
				WHERE tp.jenis_program = 'magang'
			), 0) AS total_mentor,
			COALESCE((SELECT COUNT(*) FROM peserta_program WHERE jenis_program = 'magang' AND status = 'selesai'), 0) AS penilaian_selesai,
			COALESCE((SELECT COUNT(*) FROM peserta_program WHERE jenis_program = 'magang' AND status NOT IN ('selesai', 'ditolak')), 0) AS penilaian_belum_selesai,
			COALESCE((SELECT COUNT(*) FROM peserta_program WHERE jenis_program = 'magang' AND id_tempat_program IS NULL AND status != 'ditolak'), 0) AS belum_punya_tempat,
			COALESCE((SELECT COUNT(*) FROM peserta_program WHERE jenis_program = 'magang' AND id_pembimbing_lapangan IS NULL AND status != 'ditolak'), 0) AS belum_punya_mentor,
			COALESCE((SELECT COUNT(*) FROM peserta_program WHERE jenis_program = 'magang' AND status = 'berjalan'), 0) AS sedang_melaksanakan_magang
	`
	var res DashboardAdminMagangResponse
	err := db.QueryRow(ctx, query).Scan(
		&res.TotalMahasiswa,
		&res.TempatMagang,
		&res.TempatAktif,
		&res.TotalMentor,
		&res.PenilaianSelesai,
		&res.PenilaianBelumSelesai,
		&res.BelumPunyaTempatMagang,
		&res.BelumPunyaMentor,
		&res.SedangMelaksanakanMagang,
	)
	if err != nil {
		return res, fmt.Errorf("query dashboard magang: %w", err)
	}

	if res.TotalMahasiswa > 0 {
		res.ProgresPenilaian = (res.PenilaianSelesai * 100) / res.TotalMahasiswa
	} else {
		res.ProgresPenilaian = 0
	}
	res.ProgresPenilaianPersen = fmt.Sprintf("%d%%", res.ProgresPenilaian)

	// Ambil 5 aktivitas terbaru dari log_aktivitas
	const logQuery = `
		SELECT id, nama_user, action, created_at
		FROM log_aktivitas
		ORDER BY created_at DESC, id DESC
		LIMIT 5
	`
	rows, err := db.Query(ctx, logQuery)
	if err == nil {
		defer rows.Close()
		var list []AktivitasRingkas
		for rows.Next() {
			var a AktivitasRingkas
			if err := rows.Scan(&a.ID, &a.Pengguna, &a.Aktivitas, &a.Waktu); err == nil {
				a.Judul = a.Aktivitas
				a.Deskripsi = fmt.Sprintf("Aktivitas %s oleh %s", a.Aktivitas, a.Pengguna)
				list = append(list, a)
			}
		}
		res.AktivitasTerbaru = list
	}
	if res.AktivitasTerbaru == nil {
		res.AktivitasTerbaru = []AktivitasRingkas{}
	}

	return res, nil
}
