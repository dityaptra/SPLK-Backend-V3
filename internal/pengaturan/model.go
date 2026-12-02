// Package pengaturan mengelola konfigurasi sistem per program (SMTP email, template pesan, dan batas input jurnal).
package pengaturan

import "time"

// BatasInputJurnal yang diizinkan sesuai UI Pengaturan Sistem.
const (
	BatasHarian   = "Harian"
	BatasMingguan = "Mingguan"
	BatasBulanan  = "Bulanan"
)

// PengaturanSistem mewakili baris pada tabel pengaturan_sistem.
type PengaturanSistem struct {
	ID               int       `json:"id"`
	JenisProgram     string    `json:"jenis_program"`
	UsernameEmail    string    `json:"username_email"`
	PasswordEmail    string    `json:"-"`
	IsiPesanEmail    string    `json:"isi_pesan_email"`
	BatasInputJurnal string    `json:"batas_input_jurnal"`
	UpdatedBy        *int      `json:"updated_by,omitempty"`
	UpdatedAt        time.Time `json:"updated_at"`
}
