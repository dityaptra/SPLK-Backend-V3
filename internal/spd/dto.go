package spd

import "time"

// CreateSPDRequest adalah payload untuk membuat Surat Perjalanan Dinas atau surat magang lainnya oleh pegawai/admin.
type CreateSPDRequest struct {
	IDDosen          int     `json:"id_dosen" binding:"required"`
	IDPesertaProgram int     `json:"id_peserta_program" binding:"required"`
	JenisSurat       string  `json:"jenis_surat,omitempty"` // default: spd
	NomorSurat       *string `json:"nomor_surat,omitempty" binding:"omitempty,max=100"`
	TahunSemester    *string `json:"tahun_semester,omitempty" binding:"omitempty,max=30"`
	Uraian           *string `json:"uraian,omitempty"`
	TanggalSurat     *string `json:"tanggal_surat,omitempty"` // Format: YYYY-MM-DD
	Tujuan           string  `json:"tujuan" binding:"required,max=150"`
	TanggalBerangkat string  `json:"tanggal_berangkat" binding:"required"` // Format: YYYY-MM-DD
	TanggalKembali   string  `json:"tanggal_kembali" binding:"required"`   // Format: YYYY-MM-DD
}

// UpdateSPDRequest adalah payload untuk memperbarui data Surat Perjalanan Dinas / surat magang.
type UpdateSPDRequest struct {
	IDDosen          int     `json:"id_dosen" binding:"required"`
	IDPesertaProgram int     `json:"id_peserta_program" binding:"required"`
	JenisSurat       string  `json:"jenis_surat,omitempty"`
	NomorSurat       *string `json:"nomor_surat,omitempty" binding:"omitempty,max=100"`
	TahunSemester    *string `json:"tahun_semester,omitempty" binding:"omitempty,max=30"`
	Uraian           *string `json:"uraian,omitempty"`
	TanggalSurat     *string `json:"tanggal_surat,omitempty"`
	Tujuan           string  `json:"tujuan" binding:"required,max=150"`
	TanggalBerangkat string  `json:"tanggal_berangkat" binding:"required"`
	TanggalKembali   string  `json:"tanggal_kembali" binding:"required"`
}

// SPDResponse adalah format response JSON untuk detail surat perjalanan dinas / surat magang.
type SPDResponse struct {
	ID               int       `json:"id"`
	IDDosen          int       `json:"id_dosen"`
	NamaDosen        string    `json:"nama_dosen"`
	NIPDosen         string    `json:"nip_dosen"`
	IDPesertaProgram int       `json:"id_peserta_program"`
	NamaMahasiswa    string    `json:"nama_mahasiswa"`
	NIMMahasiswa     string    `json:"nim_mahasiswa"`
	JenisProgram     string    `json:"jenis_program"`
	JenisSurat       string    `json:"jenis_surat"`
	NomorSurat       *string   `json:"nomor_surat,omitempty"`
	TahunSemester    *string   `json:"tahun_semester,omitempty"`
	Uraian           *string   `json:"uraian,omitempty"`
	TanggalSurat     *string   `json:"tanggal_surat,omitempty"`
	Tujuan           string    `json:"tujuan"`
	TanggalBerangkat string    `json:"tanggal_berangkat"` // YYYY-MM-DD
	TanggalKembali   string    `json:"tanggal_kembali"`   // YYYY-MM-DD
	FileURL          *string   `json:"file_url,omitempty"`
	DibuatOleh       int       `json:"dibuat_oleh"`
	NamaPegawai      string    `json:"nama_pegawai"`
	CreatedAt        time.Time `json:"created_at"`
}

// SPDFilter menyimpan parameter penyaringan daftar SPD / surat magang.
type SPDFilter struct {
	IDDosen          int
	IDPesertaProgram int
	JenisSurat       string
	TahunSemester    string
	Search           string
}

// ToResponse mengonversi entitas SPDDetail ke SPDResponse.
func ToResponse(d SPDDetail) SPDResponse {
	var tglSurat *string
	if d.TanggalSurat != nil {
		s := d.TanggalSurat.Format("2006-01-02")
		tglSurat = &s
	}
	jenisSurat := d.JenisSurat
	if jenisSurat == "" {
		jenisSurat = JenisSuratSPD
	}
	return SPDResponse{
		ID:               d.ID,
		IDDosen:          d.IDDosen,
		NamaDosen:        d.NamaDosen,
		NIPDosen:         d.NIPDosen,
		IDPesertaProgram: d.IDPesertaProgram,
		NamaMahasiswa:    d.NamaMahasiswa,
		NIMMahasiswa:     d.NIMMahasiswa,
		JenisProgram:     d.JenisProgram,
		JenisSurat:       jenisSurat,
		NomorSurat:       d.NomorSurat,
		TahunSemester:    d.TahunSemester,
		Uraian:           d.Uraian,
		TanggalSurat:     tglSurat,
		Tujuan:           d.Tujuan,
		TanggalBerangkat: d.TanggalBerangkat.Format("2006-01-02"),
		TanggalKembali:   d.TanggalKembali.Format("2006-01-02"),
		FileURL:          d.FileURL,
		DibuatOleh:       d.DibuatOleh,
		NamaPegawai:      d.NamaPegawai,
		CreatedAt:        d.CreatedAt,
	}
}

// ToResponses mengonversi slice SPDDetail ke slice SPDResponse.
func ToResponses(list []SPDDetail) []SPDResponse {
	res := make([]SPDResponse, len(list))
	for i, item := range list {
		res[i] = ToResponse(item)
	}
	return res
}
