// Package dashboard menyediakan data agregat statistik sistem untuk halaman dashboard pengguna.
package dashboard

import "time"

// DashboardStatsResponse adalah DTO response ringkasan statistik agregat dashboard.
type DashboardStatsResponse struct {
	RingkasanPengguna RingkasanPengguna            `json:"ringkasan_pengguna"`
	RingkasanProgram  RingkasanProgram             `json:"ringkasan_program"`
	RingkasanStatus   RingkasanStatus              `json:"ringkasan_status"`
	RingkasanTempat   RingkasanTempat              `json:"ringkasan_tempat"`
	RingkasanKegiatan RingkasanKegiatan            `json:"ringkasan_kegiatan"`
	RingkasanNilai    RingkasanNilai               `json:"ringkasan_nilai"`
	PeriodeAktif      []PeriodeRingkas             `json:"periode_aktif"`
	DashboardMagang   DashboardAdminMagangResponse `json:"dashboard_magang"`
	UserContext       UserContextStats             `json:"user_context"`
}

// DashboardAdminMagangResponse mendefinisikan data card dan widget untuk halaman Dashboard Admin/Operator Magang.
type DashboardAdminMagangResponse struct {
	TotalMahasiswa          int                `json:"total_mahasiswa"`
	TempatMagang            int                `json:"tempat_magang"`
	TempatAktif             int                `json:"tempat_aktif"`
	TotalMentor             int                `json:"total_mentor"`
	PenilaianSelesai        int                `json:"penilaian_selesai"`
	PenilaianBelumSelesai   int                `json:"penilaian_belum_selesai"`
	BelumPunyaTempatMagang  int                `json:"belum_punya_tempat_magang"`
	BelumPunyaMentor        int                `json:"belum_punya_mentor"`
	SedangMelaksanakanMagang int               `json:"sedang_melaksanakan_magang"`
	ProgresPenilaian        int                `json:"progres_penilaian"`
	ProgresPenilaianPersen  string             `json:"progres_penilaian_persen"`
	AktivitasTerbaru        []AktivitasRingkas `json:"aktivitas_terbaru"`
}

// AktivitasRingkas mewakili satu item pada widget Aktivitas Terbaru di dashboard.
type AktivitasRingkas struct {
	ID        int       `json:"id"`
	Pengguna  string    `json:"pengguna"`
	Aktivitas string    `json:"aktivitas"`
	Waktu     time.Time `json:"waktu"`
	Judul     string    `json:"judul"`
	Deskripsi string    `json:"deskripsi"`
}

// RingkasanPengguna menyimpan total akun berdasarkan peran sistem.
type RingkasanPengguna struct {
	TotalMahasiswa          int `json:"total_mahasiswa"`
	TotalDosen              int `json:"total_dosen"`
	TotalPembimbingLapangan int `json:"total_pembimbing_lapangan"`
	TotalPegawai            int `json:"total_pegawai"`
	TotalAdmin              int `json:"total_admin"`
}

// RingkasanProgram menyimpan total peserta pendaftaran per jenis program.
type RingkasanProgram struct {
	TotalPendaftaran       int `json:"total_pendaftaran"`
	TotalMagang            int `json:"total_magang"`
	TotalAsistensiMengajar int `json:"total_asistensi_mengajar"`
	TotalKKN               int `json:"total_kkn"`
}

// RingkasanStatus menyimpan total peserta pendaftaran per status siklus hidup.
type RingkasanStatus struct {
	TotalDiajukan int `json:"total_diajukan"`
	TotalBerjalan int `json:"total_berjalan"`
	TotalSelesai  int `json:"total_selesai"`
	TotalDitolak  int `json:"total_ditolak"`
}

// RingkasanTempat menyimpan total tempat program aktif per kategori.
type RingkasanTempat struct {
	TotalTempatProgram int `json:"total_tempat_program"`
	TotalMitraMagang   int `json:"total_mitra_magang"`
	TotalSekolahAM     int `json:"total_sekolah_am"`
	TotalDesaKKN       int `json:"total_desa_kkn"`
}

// RingkasanKegiatan menyimpan total aktivitas yang sudah terekam di sistem.
type RingkasanKegiatan struct {
	TotalJurnalHarian     int `json:"total_jurnal_harian"`
	TotalLogbookBimbingan int `json:"total_logbook_bimbingan"`
	TotalDokumen          int `json:"total_dokumen"`
	TotalPengumuman       int `json:"total_pengumuman"`
	TotalSPD              int `json:"total_spd"`
}

// RingkasanNilai menyimpan rekapitulasi status kelulusan dan penilaian.
type RingkasanNilai struct {
	TotalSudahDinilai int `json:"total_sudah_dinilai"`
	TotalBelumDinilai int `json:"total_belum_dinilai"`
}

// PeriodeRingkas adalah data ringkas periode program yang sedang aktif.
type PeriodeRingkas struct {
	ID            int    `json:"id"`
	Nama          string `json:"nama"`
	JenisProgram  string `json:"jenis_program"`
	TahunSemester string `json:"tahun_semester"`
	Status        string `json:"status"`
}

// UserContextStats menyimpan metrik personal pengguna yang sedang melakukan request.
type UserContextStats struct {
	PrimaryRole string                 `json:"primary_role"`
	Data        map[string]interface{} `json:"data"`
}
