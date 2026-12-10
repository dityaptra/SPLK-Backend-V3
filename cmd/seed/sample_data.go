package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"

	"splk-backend/internal/platform/security"
)

const demoPassword = "Password123!"

// seedSampleData mengisi 18 tabel master, pengguna, dan operasional secara idempoten.
func seedSampleData(ctx context.Context, tx pgx.Tx) error {
	if err := syncSequences(ctx, tx); err != nil {
		return err
	}

	passHash, err := security.HashPassword(demoPassword)
	if err != nil {
		return fmt.Errorf("hash password demo: %w", err)
	}

	// 1. Fakultas
	idFTK, err := ensureFakultas(ctx, tx, "Fakultas Teknik dan Kejuruan", "FTK")
	if err != nil {
		return err
	}
	idFIP, err := ensureFakultas(ctx, tx, "Fakultas Ilmu Pendidikan", "FIP")
	if err != nil {
		return err
	}

	// 2. Jurusan
	idJurTI, err := ensureJurusan(ctx, tx, idFTK, "Teknik Informatika", "TI")
	if err != nil {
		return err
	}
	idJurPGSD, err := ensureJurusan(ctx, tx, idFIP, "Pendidikan Dasar", "PD")
	if err != nil {
		return err
	}

	// 3. Program Studi
	idProdiPTI, err := ensureProdi(ctx, tx, idJurTI, "Pendidikan Teknik Informatika", "PTI")
	if err != nil {
		return err
	}
	idProdiSI, err := ensureProdi(ctx, tx, idJurTI, "Sistem Informasi", "SI")
	if err != nil {
		return err
	}
	idProdiPGSD, err := ensureProdi(ctx, tx, idJurPGSD, "Pendidikan Guru Sekolah Dasar", "PGSD")
	if err != nil {
		return err
	}

	// 4. Tempat Program
	idTempatMagang1, err := ensureTempat(ctx, tx, "magang", "PT Teknologi Nusantara Bali", "Jl. Gatot Subroto Barat No. 120", "Denpasar", "0361-445566")
	if err != nil {
		return err
	}
	idTempatMagang2, err := ensureTempat(ctx, tx, "magang", "CV Kreasi Digital Undiksha", "Jl. Ahmad Yani No. 45", "Singaraja", "0362-221100")
	if err != nil {
		return err
	}
	idTempatAM, err := ensureTempat(ctx, tx, "asistensi_mengajar", "SMA Negeri 1 Singaraja", "Jl. Pramuka No. 4", "Singaraja", "0362-21144")
	if err != nil {
		return err
	}
	idTempatKKN, err := ensureTempat(ctx, tx, "kkn", "Desa Tejakula", "Jl. Raya Tejakula No. 1, Buleleng", "Buleleng", "081234567890")
	if err != nil {
		return err
	}

	// 5. Akun Operator & PIC (Admin / Pegawai dengan account_type & assigned_program)
	if _, err := ensureAdminAccount(ctx, tx, "op_magang", "op.magang@splk.undiksha.ac.id", passHash, "OPM001", "Operator Magang", strPtr("operator"), strPtr("magang")); err != nil {
		return err
	}
	if _, err := ensureAdminAccount(ctx, tx, "op_kkn", "op.kkn@splk.undiksha.ac.id", passHash, "OPK001", "Operator KKN", strPtr("operator"), strPtr("kkn")); err != nil {
		return err
	}
	if _, err := ensureAdminAccount(ctx, tx, "op_am", "op.am@splk.undiksha.ac.id", passHash, "OPA001", "Operator Asistensi Mengajar", strPtr("operator"), strPtr("am")); err != nil {
		return err
	}

	idUserPegawai, idPegawai, err := ensurePegawaiAccount(ctx, tx, "pic_magang", "pic.magang@splk.undiksha.ac.id", passHash, "199003152015041001", "I Gede Arta Wijaya", "PIC Magang FTK", strPtr("pic"), strPtr("magang"))
	if err != nil {
		return err
	}

	// 6. Dosen
	idUserDosen1, idDosen1, err := ensureDosenAccount(ctx, tx, "dosen1", "dosen1@splk.undiksha.ac.id", passHash, "198501012010121001", "I Wayan Sudarma", idProdiPTI, "Dr.", "M.Kom.", nil)
	if err != nil {
		return err
	}
	_, idDosen2, err := ensureDosenAccount(ctx, tx, "dosen2", "dosen2@splk.undiksha.ac.id", passHash, "198805122014042002", "Ni Luh Putu Dewi", idProdiPGSD, "", "M.Pd.", nil)
	if err != nil {
		return err
	}
	idUserDosenMagang1, idDosenMagang1, err := ensureDosenAccount(ctx, tx, "dosen_magang1", "dosen.magang1@splk.undiksha.ac.id", passHash, "198601012012121001", "Made Adi Pratama", idProdiPTI, "Dr.", "M.Kom.", strPtr("magang"))
	if err != nil {
		return err
	}
	_, idDosenKKN1, err := ensureDosenAccount(ctx, tx, "dosen_kkn1", "dosen.kkn1@splk.undiksha.ac.id", passHash, "198702022013121002", "Nyoman Putra Jaya", idProdiSI, "Dr.", "M.Si.", strPtr("kkn"))
	if err != nil {
		return err
	}
	_, idDosenAM1, err := ensureDosenAccount(ctx, tx, "dosen_am1", "dosen.am1@splk.undiksha.ac.id", passHash, "198903032015042003", "Ni Putu Ayu Lestari", idProdiPGSD, "", "M.Pd.", strPtr("am"))
	if err != nil {
		return err
	}

	// 7. Mahasiswa
	idUserMhs1, idMhs1, err := ensureMahasiswaAccount(ctx, tx, "mhs_magang1", "mhs.magang1@undiksha.ac.id", passHash, "2315051001", "Budi Santoso", idProdiPTI, 2023, 6, "081234560001")
	if err != nil {
		return err
	}
	_, idMhs2, err := ensureMahasiswaAccount(ctx, tx, "mhs_magang2", "mhs.magang2@undiksha.ac.id", passHash, "2315051002", "Siti Aminah", idProdiSI, 2023, 6, "081234560002")
	if err != nil {
		return err
	}
	idUserMhs3, idMhs3, err := ensureMahasiswaAccount(ctx, tx, "mhs_am1", "mhs.am1@undiksha.ac.id", passHash, "2315051003", "Made Wirawan", idProdiPGSD, 2023, 6, "081234560003")
	if err != nil {
		return err
	}
	idUserMhs4, idMhs4, err := ensureMahasiswaAccount(ctx, tx, "mhs_kkn1", "mhs.kkn1@undiksha.ac.id", passHash, "2315051004", "Ketut Sari", idProdiPTI, 2023, 6, "081234560004")
	if err != nil {
		return err
	}

	// 8. Pembimbing Lapangan (Mentor, Guru Pamong, Kepala Desa)
	idUserMentor1, idMentor1, err := ensurePembimbingLapanganAccount(ctx, tx, "mentor1", "mentor1@mitra.co.id", passHash, "mentor", idTempatMagang1, "Putu Agus Pratama", "Senior Software Engineer", "081338001122")
	if err != nil {
		return err
	}
	_, idGuruPamong1, err := ensurePembimbingLapanganAccount(ctx, tx, "gurupamong1", "gurupamong1@sman1sgr.sch.id", passHash, "guru_pamong", idTempatAM, "Ni Made Suryani, S.Pd.", "Guru Pamong Matematika", "081338002233")
	if err != nil {
		return err
	}
	_, idKades1, err := ensurePembimbingLapanganAccount(ctx, tx, "kades1", "kades1@tejakula.desa.id", passHash, "kepala_desa", idTempatKKN, "I Ketut Suardana", "Perbekel Desa Tejakula", "081338003344")
	if err != nil {
		return err
	}

	// 9. Periode
	idPeriodeMagang, err := ensurePeriode(ctx, tx, "Magang Industri 2026/2027 Gasal", "magang", "2026/2027 Gasal", idPegawai)
	if err != nil {
		return err
	}
	idPeriodeAM, err := ensurePeriode(ctx, tx, "Asistensi Mengajar 2026/2027 Gasal", "asistensi_mengajar", "2026/2027 Gasal", idPegawai)
	if err != nil {
		return err
	}
	idPeriodeKKN, err := ensurePeriode(ctx, tx, "KKN Terpadu 2026/2027 Gasal", "kkn", "2026/2027 Gasal", idPegawai)
	if err != nil {
		return err
	}

	// 10. Kelompok KKN
	idKelompokKKN, err := ensureKelompokKKN(ctx, tx, idPeriodeKKN, idTempatKKN, idDosenKKN1, idKades1, "Kelompok KKN Tejakula 01")
	if err != nil {
		return err
	}

	// 11. Peserta Program
	idPesertaMagang1, err := ensurePeserta(ctx, tx, idMhs1, idPeriodeMagang, "magang", idTempatMagang1, &idDosenMagang1, &idDosen2, &idMentor1, nil, false, "berjalan", nil, "")
	if err != nil {
		return err
	}
	idPesertaMagang2, err := ensurePeserta(ctx, tx, idMhs2, idPeriodeMagang, "magang", idTempatMagang2, &idDosen1, &idDosen2, &idMentor1, nil, false, "selesai", float64Ptr(88.00), "A")
	if err != nil {
		return err
	}
	idPesertaAM1, err := ensurePeserta(ctx, tx, idMhs3, idPeriodeAM, "asistensi_mengajar", idTempatAM, &idDosenAM1, &idDosen2, &idGuruPamong1, nil, false, "berjalan", nil, "")
	if err != nil {
		return err
	}
	idPesertaKKN1, err := ensurePeserta(ctx, tx, idMhs4, idPeriodeKKN, "kkn", idTempatKKN, &idDosenKKN1, nil, &idKades1, &idKelompokKKN, true, "berjalan", nil, "")
	if err != nil {
		return err
	}

	// 12. Jurnal Harian
	today := time.Now().Format("2006-01-02")
	if err := ensureJurnal(ctx, tx, idPesertaMagang1, today, "Implementasi REST API Modul Autentikasi", "Mengerjakan endpoint login dan validasi token JWT bersama tim backend.", "Penyesuaian format payload frontend", "Koordinasi API contract dengan tim FE", "disetujui", &idUserDosenMagang1); err != nil {
		return err
	}
	if err := ensureJurnal(ctx, tx, idPesertaAM1, today, "Observasi Kelas X MIPA 1", "Mendampingi guru pamong menyusun perangkat pembelajaran dan modul ajar.", "Manajemen waktu diskusi kelompok", "Menyiapkan lembar kerja terstruktur", "disubmit", nil); err != nil {
		return err
	}
	if err := ensureJurnal(ctx, tx, idPesertaKKN1, today, "Sosialisasi Program Kerja Desa Tejakula", "Koordinasi bersama perangkat desa terkait program digitalisasi arsip surat.", "Keterbatasan jaringan internet di balai desa", "Menggunakan hotspot cadangan", "disubmit", nil); err != nil {
		return err
	}

	// 13. Logbook Bimbingan
	if err := ensureLogbook(ctx, tx, idPesertaMagang1, idDosenMagang1, today, "Review Progres Backend Minggu ke-2", "Lanjutkan pengujian unit dan integrasi database."); err != nil {
		return err
	}
	if err := ensureLogbook(ctx, tx, idPesertaAM1, idDosenAM1, today, "Evaluasi Perangkat Pembelajaran", "RPP sudah baik, tambahkan asesmen formatif."); err != nil {
		return err
	}
	if err := ensureLogbook(ctx, tx, idPesertaKKN1, idDosenKKN1, today, "Monitoring Program Kerja Kelompok", "Pastikan dokumentasi kegiatan diunggah berkala."); err != nil {
		return err
	}

	// 14. Dokumen
	if err := ensureDokumen(ctx, tx, &idPesertaMagang1, nil, "mou", "mou_pt_teknologi_nusantara.pdf", "/uploads/demo/mou_pt_teknologi_nusantara.pdf", idUserMhs1); err != nil {
		return err
	}
	if err := ensureDokumen(ctx, tx, &idPesertaMagang1, nil, "surat_ijin_ortu", "surat_ijin_ortu_budi.pdf", "/uploads/demo/surat_ijin_ortu_budi.pdf", idUserMhs1); err != nil {
		return err
	}
	if err := ensureDokumen(ctx, tx, &idPesertaAM1, nil, "proker", "proker_am_sman1_singaraja.pdf", "/uploads/demo/proker_am_sman1_singaraja.pdf", idUserMhs3); err != nil {
		return err
	}
	if err := ensureDokumen(ctx, tx, nil, &idKelompokKKN, "proker", "proker_kkn_tejakula_01.pdf", "/uploads/demo/proker_kkn_tejakula_01.pdf", idUserMhs4); err != nil {
		return err
	}

	// 15. Instrumen Penilaian
	idInstMagangDospem1, err := ensureInstrumen(ctx, tx, "magang", "Penguasaan Materi & Teknis", 50.00, "dosen_pembimbing", "")
	if err != nil {
		return err
	}
	idInstMagangDospem2, err := ensureInstrumen(ctx, tx, "magang", "Laporan & Presentasi", 50.00, "dosen_pembimbing", "")
	if err != nil {
		return err
	}
	idInstMagangMentor1, err := ensureInstrumen(ctx, tx, "magang", "Disiplin & Etika Kerja", 50.00, "pembimbing_lapangan", "")
	if err != nil {
		return err
	}
	idInstMagangMentor2, err := ensureInstrumen(ctx, tx, "magang", "Kualitas Hasil Pekerjaan", 50.00, "pembimbing_lapangan", "")
	if err != nil {
		return err
	}
	if _, err := ensureInstrumen(ctx, tx, "asistensi_mengajar", "Observasi & Orientasi (Dosen)", 50.00, "dosen_pembimbing", "observasi_orientasi"); err != nil {
		return err
	}
	if _, err := ensureInstrumen(ctx, tx, "asistensi_mengajar", "Observasi & Orientasi (Guru)", 50.00, "pembimbing_lapangan", "observasi_orientasi"); err != nil {
		return err
	}
	if _, err := ensureInstrumen(ctx, tx, "asistensi_mengajar", "Mengajar & Non-Mengajar (Dosen)", 50.00, "dosen_pembimbing", "mengajar_non_mengajar"); err != nil {
		return err
	}
	if _, err := ensureInstrumen(ctx, tx, "asistensi_mengajar", "Mengajar & Non-Mengajar (Guru)", 50.00, "pembimbing_lapangan", "mengajar_non_mengajar"); err != nil {
		return err
	}
	if _, err := ensureInstrumen(ctx, tx, "asistensi_mengajar", "PIPS (Dosen)", 50.00, "dosen_pembimbing", "pips"); err != nil {
		return err
	}
	if _, err := ensureInstrumen(ctx, tx, "asistensi_mengajar", "PIPS (Kepala Sekolah)", 50.00, "pembimbing_lapangan", "pips"); err != nil {
		return err
	}
	if _, err := ensureInstrumen(ctx, tx, "kkn", "Sikap & Kerjasama (Teman Sejawat)", 50.00, "teman_sejawat", "sikap"); err != nil {
		return err
	}
	if _, err := ensureInstrumen(ctx, tx, "kkn", "Sikap & Pengabdian (Kepala Desa)", 50.00, "pembimbing_lapangan", "sikap"); err != nil {
		return err
	}
	if _, err := ensureInstrumen(ctx, tx, "kkn", "Laporan Individu", 100.00, "dosen_pembimbing", "laporan_individu"); err != nil {
		return err
	}
	if _, err := ensureInstrumen(ctx, tx, "kkn", "Ujian Kelompok", 100.00, "dosen_penguji", "ujian_kelompok"); err != nil {
		return err
	}

	// 16. Penilaian & Kelulusan Penguji (untuk peserta Magang yang berstatus selesai)
	if err := ensurePenilaian(ctx, tx, idPesertaMagang2, idInstMagangDospem1, idUserDosen1, 90.00, "Penguasaan teknis sangat baik"); err != nil {
		return err
	}
	if err := ensurePenilaian(ctx, tx, idPesertaMagang2, idInstMagangDospem2, idUserDosen1, 88.00, "Laporan tersusun rapi"); err != nil {
		return err
	}
	if err := ensurePenilaian(ctx, tx, idPesertaMagang2, idInstMagangMentor1, idUserMentor1, 87.00, "Disiplin dan komunikatif"); err != nil {
		return err
	}
	if err := ensurePenilaian(ctx, tx, idPesertaMagang2, idInstMagangMentor2, idUserMentor1, 86.00, "Target pekerjaan tercapai"); err != nil {
		return err
	}
	if err := ensureKelulusanPenguji(ctx, tx, idPesertaMagang2, idDosen2, "Lulus", "Layak lulus program magang"); err != nil {
		return err
	}

	// 17. Pengumuman
	if err := ensurePengumuman(ctx, tx, "Pembukaan Pendaftaran SPLK Semester Gasal 2026/2027", "Pendaftaran program Magang, Asistensi Mengajar, dan KKN resmi dibuka. Silakan melengkapi berkas persyaratan sebelum batas waktu.", "publish", nil, idUserPegawai); err != nil {
		return err
	}
	if err := ensurePengumuman(ctx, tx, "Batas Akhir Unggah Dokumen Persyaratan Magang", "Mahasiswa peserta magang wajib mengunggah MoU dan Surat Ijin Orang Tua agar status pendaftaran berubah menjadi berjalan.", "publish", strPtr("mahasiswa"), idUserPegawai); err != nil {
		return err
	}
	if err := ensurePengumuman(ctx, tx, "Draf Jadwal Monitoring dan Evaluasi Lapangan", "Draf internal jadwal monev dosen pembimbing ke lokasi mitra.", "draft", strPtr("dosen"), idUserPegawai); err != nil {
		return err
	}

	// 18. Surat Perjalanan Dinas (SPD)
	if err := ensureSPD(ctx, tx, idDosen1, idPesertaMagang1, "PT Teknologi Nusantara Bali, Denpasar", today, today, idPegawai); err != nil {
		return err
	}
	if err := ensureSPD(ctx, tx, idDosen1, idPesertaKKN1, "Kantor Perbekel Desa Tejakula, Buleleng", today, today, idPegawai); err != nil {
		return err
	}

	// 19. Piagam Guru Pamong AM
	if err := ensurePiagamAM(ctx, tx, &idGuruPamong1, &idTempatAM, &idPeriodeAM,
		"Piagam Penghargaan Guru Pamong Asistensi Mengajar",
		"421.3/UNDIKSHA/AM-GP/2026/001",
		"SMA Negeri 1 Singaraja",
		"Tahun Ajaran 2026, Semester Ganjil",
		strPtr("2026-11-15"),
		"tersedia",
		strPtr("am/piagam/demo_piagam_gp_001.pdf"),
		strPtr("piagam_guru_pamong_001.pdf"),
		idUserPegawai,
	); err != nil {
		return err
	}
	if err := ensurePiagamAM(ctx, tx, &idGuruPamong1, &idTempatAM, &idPeriodeAM,
		"Sertifikat Pembimbingan Orientasi & Implementasi Program",
		"421.3/UNDIKSHA/AM-GP/2026/014",
		"SMA Negeri 1 Singaraja",
		"Tahun Ajaran 2026, Semester Ganjil",
		strPtr("2026-12-04"),
		"tersedia",
		strPtr("am/piagam/demo_sertifikat_gp_014.pdf"),
		strPtr("sertifikat_pembimbingan_014.pdf"),
		idUserPegawai,
	); err != nil {
		return err
	}
	if err := ensurePiagamAM(ctx, tx, &idGuruPamong1, &idTempatAM, &idPeriodeAM,
		"Piagam Penilaian Akhir Mahasiswa Asistensi Mengajar",
		"421.3/UNDIKSHA/AM-GP/2026/029",
		"SMA Negeri 1 Singaraja",
		"Tahun Ajaran 2026, Semester Ganjil",
		nil,
		"menunggu_terbit",
		nil,
		nil,
		idUserPegawai,
	); err != nil {
		return err
	}

	slog.Info("seed data awal 18 tabel selesai", "password_demo", demoPassword)
	return nil
}

func syncSequences(ctx context.Context, tx pgx.Tx) error {
	tables := []string{
		"users", "fakultas", "jurusan", "program_studi",
		"mahasiswa", "dosen", "pegawai", "admin",
		"tempat_program", "pembimbing_lapangan", "periode", "kelompok_kkn",
		"peserta_program", "jurnal_harian", "logbook_bimbingan",
		"instrumen_penilaian", "penilaian", "dokumen",
		"surat_perjalanan_dinas", "pengumuman", "piagam_am",
	}
	for _, tbl := range tables {
		q := fmt.Sprintf("SELECT setval(pg_get_serial_sequence('%s', 'id'), COALESCE((SELECT MAX(id) FROM %s), 1), (SELECT COUNT(*) > 0 FROM %s))", tbl, tbl, tbl)
		if _, err := tx.Exec(ctx, q); err != nil {
			return fmt.Errorf("sync sequence %s: %w", tbl, err)
		}
	}
	return nil
}

func strPtr(s string) *string       { return &s }
func float64Ptr(f float64) *float64 { return &f }

func ensurePiagamAM(ctx context.Context, tx pgx.Tx, plID, tempatID, periodeID *int, judul, nomor, sekolah, periode string, tglTerbit *string, status string, fileURL, fileNama *string, uploadedBy int) error {
	var id int
	err := tx.QueryRow(ctx, `SELECT id FROM piagam_am WHERE nomor_piagam = $1`, nomor).Scan(&id)
	if err == nil {
		return nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO piagam_am (
			id_pembimbing_lapangan, id_tempat_program, id_periode,
			judul, nomor_piagam, sekolah_mitra, nama_periode, tanggal_terbit,
			status, file_url, file_nama, uploaded_by
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, NULLIF($8, '')::date, $9, $10, $11, $12)
	`, plID, tempatID, periodeID, judul, nomor, sekolah, periode, tglTerbit, status, fileURL, fileNama, uploadedBy)
	return err
}

func ensureFakultas(ctx context.Context, tx pgx.Tx, nama, kode string) (int, error) {
	var id int
	err := tx.QueryRow(ctx, `SELECT id FROM fakultas WHERE kode = $1 OR nama = $2 LIMIT 1`, kode, nama).Scan(&id)
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return 0, fmt.Errorf("cek fakultas %s: %w", kode, err)
	}
	err = tx.QueryRow(ctx, `INSERT INTO fakultas (nama, kode) VALUES ($1, $2) RETURNING id`, nama, kode).Scan(&id)
	return id, err
}

func ensureJurusan(ctx context.Context, tx pgx.Tx, fakID int, nama, kode string) (int, error) {
	var id int
	err := tx.QueryRow(ctx, `SELECT id FROM jurusan WHERE kode_jurusan = $1 AND id_fakultas = $2`, kode, fakID).Scan(&id)
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return 0, fmt.Errorf("cek jurusan %s: %w", kode, err)
	}
	err = tx.QueryRow(ctx, `INSERT INTO jurusan (id_fakultas, nama, kode_jurusan) VALUES ($1, $2, $3) RETURNING id`, fakID, nama, kode).Scan(&id)
	return id, err
}

func ensureProdi(ctx context.Context, tx pgx.Tx, jurID int, nama, kode string) (int, error) {
	var id int
	err := tx.QueryRow(ctx, `SELECT id FROM program_studi WHERE kode = $1 AND id_jurusan = $2`, kode, jurID).Scan(&id)
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return 0, fmt.Errorf("cek prodi %s: %w", kode, err)
	}
	err = tx.QueryRow(ctx, `INSERT INTO program_studi (id_jurusan, nama, kode) VALUES ($1, $2, $3) RETURNING id`, jurID, nama, kode).Scan(&id)
	return id, err
}

func ensureTempat(ctx context.Context, tx pgx.Tx, jenis, nama, alamat, kota, kontak string) (int, error) {
	var id int
	err := tx.QueryRow(ctx, `SELECT id FROM tempat_program WHERE jenis_program = $1 AND nama = $2`, jenis, nama).Scan(&id)
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return 0, fmt.Errorf("cek tempat %s: %w", nama, err)
	}
	err = tx.QueryRow(ctx, `INSERT INTO tempat_program (jenis_program, nama, alamat, kota, kontak, is_aktif) VALUES ($1, $2, $3, $4, $5, true) RETURNING id`, jenis, nama, alamat, kota, kontak).Scan(&id)
	return id, err
}

func ensureUserWithRole(ctx context.Context, tx pgx.Tx, username, email, passHash, roleName string, accountType, assignedProgram *string) (int, error) {
	var userID int
	err := tx.QueryRow(ctx, `SELECT id FROM users WHERE username = $1`, username).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		err = tx.QueryRow(ctx, `
			INSERT INTO users (username, email, password_hash, is_active, account_type, assigned_program)
			VALUES ($1, $2, $3, true, $4, $5)
			RETURNING id
		`, username, email, passHash, accountType, assignedProgram).Scan(&userID)
		if err != nil {
			return 0, fmt.Errorf("insert user %s: %w", username, err)
		}
	} else if err != nil {
		return 0, fmt.Errorf("cek user %s: %w", username, err)
	}

	var roleID int
	if err := tx.QueryRow(ctx, `SELECT id FROM roles WHERE nama = $1`, roleName).Scan(&roleID); err != nil {
		return 0, fmt.Errorf("ambil role %s: %w", roleName, err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO user_roles (id_user, id_role) VALUES ($1, $2) ON CONFLICT (id_user, id_role) DO NOTHING`, userID, roleID); err != nil {
		return 0, fmt.Errorf("assign role %s ke %s: %w", roleName, username, err)
	}
	return userID, nil
}

func ensureAdminAccount(ctx context.Context, tx pgx.Tx, username, email, passHash, nip, nama string, accountType, assignedProgram *string) (int, error) {
	userID, err := ensureUserWithRole(ctx, tx, username, email, passHash, "admin", accountType, assignedProgram)
	if err != nil {
		return 0, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO admin (id_user, nip, nama) VALUES ($1, $2, $3) ON CONFLICT (id_user) DO NOTHING`, userID, nip, nama); err != nil {
		return 0, fmt.Errorf("insert admin %s: %w", username, err)
	}
	return userID, nil
}

func ensurePegawaiAccount(ctx context.Context, tx pgx.Tx, username, email, passHash, nip, nama, jabatan string, accountType, assignedProgram *string) (int, int, error) {
	userID, err := ensureUserWithRole(ctx, tx, username, email, passHash, "pegawai", accountType, assignedProgram)
	if err != nil {
		return 0, 0, err
	}
	var pegID int
	err = tx.QueryRow(ctx, `SELECT id FROM pegawai WHERE id_user = $1`, userID).Scan(&pegID)
	if errors.Is(err, pgx.ErrNoRows) {
		err = tx.QueryRow(ctx, `INSERT INTO pegawai (id_user, nip, nama, jabatan) VALUES ($1, $2, $3, $4) RETURNING id`, userID, nip, nama, jabatan).Scan(&pegID)
	}
	return userID, pegID, err
}

func ensureDosenAccount(ctx context.Context, tx pgx.Tx, username, email, passHash, nip, nama string, prodiID int, gelarDepan, gelarBelakang string, assignedProgram *string) (int, int, error) {
	userID, err := ensureUserWithRole(ctx, tx, username, email, passHash, "dosen", nil, assignedProgram)
	if err != nil {
		return 0, 0, err
	}
	var dosenID int
	err = tx.QueryRow(ctx, `SELECT id FROM dosen WHERE id_user = $1`, userID).Scan(&dosenID)
	if errors.Is(err, pgx.ErrNoRows) {
		err = tx.QueryRow(ctx, `INSERT INTO dosen (id_user, nip, nama, id_prodi, gelar_depan, gelar_belakang) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`, userID, nip, nama, prodiID, gelarDepan, gelarBelakang).Scan(&dosenID)
	}
	return userID, dosenID, err
}

func ensureMahasiswaAccount(ctx context.Context, tx pgx.Tx, username, email, passHash, nim, nama string, prodiID, angkatan, semester int, noHP string) (int, int, error) {
	userID, err := ensureUserWithRole(ctx, tx, username, email, passHash, "mahasiswa", nil, nil)
	if err != nil {
		return 0, 0, err
	}
	var mhsID int
	err = tx.QueryRow(ctx, `SELECT id FROM mahasiswa WHERE id_user = $1`, userID).Scan(&mhsID)
	if errors.Is(err, pgx.ErrNoRows) {
		err = tx.QueryRow(ctx, `INSERT INTO mahasiswa (id_user, nim, nama, id_prodi, angkatan, semester_sekarang, no_hp) VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`, userID, nim, nama, prodiID, angkatan, semester, noHP).Scan(&mhsID)
	}
	return userID, mhsID, err
}

func ensurePembimbingLapanganAccount(ctx context.Context, tx pgx.Tx, username, email, passHash, jenis string, tempatID int, nama, jabatan, kontak string) (int, int, error) {
	userID, err := ensureUserWithRole(ctx, tx, username, email, passHash, "pembimbing_lapangan", nil, nil)
	if err != nil {
		return 0, 0, err
	}
	var plID int
	err = tx.QueryRow(ctx, `SELECT id FROM pembimbing_lapangan WHERE id_user = $1`, userID).Scan(&plID)
	if errors.Is(err, pgx.ErrNoRows) {
		err = tx.QueryRow(ctx, `INSERT INTO pembimbing_lapangan (jenis, id_tempat_program, id_user, nama, jabatan, kontak) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`, jenis, tempatID, userID, nama, jabatan, kontak).Scan(&plID)
	}
	return userID, plID, err
}

func ensurePeriode(ctx context.Context, tx pgx.Tx, nama, jenis, tahunSemester string, dibuatOleh int) (int, error) {
	var id int
	err := tx.QueryRow(ctx, `SELECT id FROM periode WHERE nama = $1 AND jenis_program = $2`, nama, jenis).Scan(&id)
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return 0, err
	}
	now := time.Now()
	buka := now.AddDate(0, -1, 0).Format("2006-01-02")
	tutup := now.AddDate(0, 2, 0).Format("2006-01-02")
	mulai := now.AddDate(0, -1, 0).Format("2006-01-02")
	selesai := now.AddDate(0, 4, 0).Format("2006-01-02")
	err = tx.QueryRow(ctx, `
		INSERT INTO periode (nama, jenis_program, tahun_semester, tanggal_mulai, tanggal_selesai, tanggal_buka_daftar, tanggal_tutup_daftar, status, dibuat_oleh)
		VALUES ($1, $2, $3, $4, $5, $6, $7, 'aktif', $8)
		RETURNING id
	`, nama, jenis, tahunSemester, mulai, selesai, buka, tutup, dibuatOleh).Scan(&id)
	return id, err
}

func ensureKelompokKKN(ctx context.Context, tx pgx.Tx, periodeID, tempatID, dosenID, kadesID int, namaKelompok string) (int, error) {
	var id int
	err := tx.QueryRow(ctx, `SELECT id FROM kelompok_kkn WHERE id_periode = $1 AND nama_kelompok = $2`, periodeID, namaKelompok).Scan(&id)
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return 0, err
	}
	err = tx.QueryRow(ctx, `
		INSERT INTO kelompok_kkn (id_periode, id_tempat_program, id_dosen_pembimbing, id_pembimbing_lapangan, nama_kelompok)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id
	`, periodeID, tempatID, dosenID, kadesID, namaKelompok).Scan(&id)
	return id, err
}

func ensurePeserta(ctx context.Context, tx pgx.Tx, mhsID, periodeID int, jenis string, tempatID int, dospemID, pengujiID, plID, kelompokID *int, isKetua bool, status string, nilaiAkhir *float64, grade string) (int, error) {
	var id int
	err := tx.QueryRow(ctx, `SELECT id FROM peserta_program WHERE id_mahasiswa = $1 AND id_periode = $2`, mhsID, periodeID).Scan(&id)
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return 0, err
	}
	var gradePtr *string
	var sksPtr *int
	if grade != "" {
		gradePtr = &grade
		sks := 20
		sksPtr = &sks
	}
	err = tx.QueryRow(ctx, `
		INSERT INTO peserta_program (
			id_mahasiswa, id_periode, jenis_program, id_tempat_program,
			id_dosen_pembimbing, id_dosen_penguji, id_pembimbing_lapangan, id_kelompok_kkn,
			is_ketua, status, nilai_akhir, grade_huruf, sks_diakui
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		RETURNING id
	`, mhsID, periodeID, jenis, tempatID, dospemID, pengujiID, plID, kelompokID, isKetua, status, nilaiAkhir, gradePtr, sksPtr).Scan(&id)
	return id, err
}

func ensureJurnal(ctx context.Context, tx pgx.Tx, pesertaID int, tanggal, judul, isi, kendala, solusi, status string, reviewedBy *int) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO jurnal_harian (id_peserta_program, tanggal, judul, isi, kendala, solusi, status, reviewed_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (id_peserta_program, tanggal) DO NOTHING
	`, pesertaID, tanggal, judul, isi, kendala, solusi, status, reviewedBy)
	return err
}

func ensureLogbook(ctx context.Context, tx pgx.Tx, pesertaID, dosenID int, tanggal, topik, catatan string) error {
	var exists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM logbook_bimbingan WHERE id_peserta_program = $1 AND topik_bimbingan = $2)`, pesertaID, topik).Scan(&exists); err != nil {
		return err
	}
	if exists {
		return nil
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO logbook_bimbingan (id_peserta_program, id_dosen, tanggal, topik_bimbingan, catatan)
		VALUES ($1, $2, $3, $4, $5)
	`, pesertaID, dosenID, tanggal, topik, catatan)
	return err
}

func ensureDokumen(ctx context.Context, tx pgx.Tx, pesertaID, kelompokID *int, jenis, namaFile, fileURL string, diunggahOleh int) error {
	var exists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM dokumen WHERE nama_file = $1)`, namaFile).Scan(&exists); err != nil {
		return err
	}
	if exists {
		return nil
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO dokumen (id_peserta_program, id_kelompok_kkn, jenis_dokumen, nama_file, file_url, ukuran_file, mime_type, diunggah_oleh, is_verified)
		VALUES ($1, $2, $3, $4, $5, 102400, 'application/pdf', $6, true)
	`, pesertaID, kelompokID, jenis, namaFile, fileURL, diunggahOleh)
	return err
}

func ensureInstrumen(ctx context.Context, tx pgx.Tx, jenis, namaAspek string, bobot float64, rolePenilai, komponen string) (int, error) {
	var id int
	err := tx.QueryRow(ctx, `SELECT id FROM instrumen_penilaian WHERE jenis_program = $1 AND nama_aspek = $2 AND role_penilai = $3`, jenis, namaAspek, rolePenilai).Scan(&id)
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return 0, err
	}
	err = tx.QueryRow(ctx, `
		INSERT INTO instrumen_penilaian (jenis_program, nama_aspek, bobot, role_penilai, komponen)
		VALUES ($1, $2, $3, $4, NULLIF($5, ''))
		RETURNING id
	`, jenis, namaAspek, bobot, rolePenilai, komponen).Scan(&id)
	return id, err
}

func ensurePenilaian(ctx context.Context, tx pgx.Tx, pesertaID, instrumenID, penilaiUserID int, nilai float64, catatan string) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO penilaian (id_peserta_program, id_instrumen, id_penilai, nilai, catatan)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (id_peserta_program, id_instrumen, id_penilai) DO NOTHING
	`, pesertaID, instrumenID, penilaiUserID, nilai, catatan)
	return err
}

func ensureKelulusanPenguji(ctx context.Context, tx pgx.Tx, pesertaID, dosenPengujiID int, status, catatan string) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO kelulusan_penguji (id_peserta_program, id_dosen_penguji, status_kelulusan, catatan)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (id_peserta_program) DO NOTHING
	`, pesertaID, dosenPengujiID, status, catatan)
	return err
}

func ensurePengumuman(ctx context.Context, tx pgx.Tx, judul, isi, status string, targetRole *string, dibuatOleh int) error {
	var exists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM pengumuman WHERE judul = $1)`, judul).Scan(&exists); err != nil {
		return err
	}
	if exists {
		return nil
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO pengumuman (judul, isi, status, target_role, dibuat_oleh)
		VALUES ($1, $2, $3, $4, $5)
	`, judul, isi, status, targetRole, dibuatOleh)
	return err
}

func ensureSPD(ctx context.Context, tx pgx.Tx, dosenID, pesertaID int, tujuan, berangkat, kembali string, dibuatOleh int) error {
	var exists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM surat_perjalanan_dinas WHERE id_dosen = $1 AND id_peserta_program = $2)`, dosenID, pesertaID).Scan(&exists); err != nil {
		return err
	}
	if exists {
		return nil
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO surat_perjalanan_dinas (id_dosen, id_peserta_program, tujuan, tanggal_berangkat, tanggal_kembali, dibuat_oleh)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, dosenID, pesertaID, tujuan, berangkat, kembali, dibuatOleh)
	return err
}
