package pengumuman

import (
	"strings"
	"time"
)

// CreatePengumumanRequest mendefinisikan payload untuk pembuatan pengumuman baru oleh admin/operator.
type CreatePengumumanRequest struct {
	Judul        string  `json:"judul" form:"judul" binding:"required,max=150"`
	Isi          string  `json:"isi" form:"isi" binding:"required"`
	Status       string  `json:"status" form:"status"` // "draft" / "publish" (default: "draft")
	LampiranURL  *string `json:"lampiran_url,omitempty" form:"lampiran_url"`
	LampiranNama *string `json:"lampiran_nama,omitempty" form:"lampiran_nama"`
	TargetRole   *string `json:"target_role,omitempty" form:"target_role"` // Jika null/kosong, berarti untuk semua role
}

// UpdatePengumumanRequest mendefinisikan payload untuk memperbarui pengumuman oleh admin/operator.
type UpdatePengumumanRequest struct {
	Judul        string  `json:"judul" form:"judul" binding:"required,max=150"`
	Isi          string  `json:"isi" form:"isi" binding:"required"`
	Status       string  `json:"status" form:"status"`
	LampiranURL  *string `json:"lampiran_url,omitempty" form:"lampiran_url"`
	LampiranNama *string `json:"lampiran_nama,omitempty" form:"lampiran_nama"`
	TargetRole   *string `json:"target_role,omitempty" form:"target_role"`
}

// PengumumanResponse mendefinisikan format JSON response untuk detail dan item pengumuman.
type PengumumanResponse struct {
	ID            int       `json:"id"`
	Judul         string    `json:"judul"`
	Isi           string    `json:"isi"`
	Status        string    `json:"status"` // "draft" atau "publish"
	LampiranURL   *string   `json:"lampiran_url,omitempty"`
	LampiranNama  *string   `json:"lampiran_nama,omitempty"`
	DibuatOleh    *int      `json:"dibuat_oleh,omitempty"`
	NamaPembuat   *string   `json:"nama_pembuat,omitempty"`
	TanggalTerbit time.Time `json:"tanggal_terbit"`
	TargetRole    *string   `json:"target_role,omitempty"`
}

// PengumumanFilter menyimpan kriteria filter untuk daftar pengumuman.
type PengumumanFilter struct {
	TargetRole string
	Search     string
	Status     string // "draft", "publish", atau kosong untuk semua (admin)
}

// NormalizeStatus mengubah variasi input status ("Draf", "draft", "Publish", "publish") ke format standar.
func NormalizeStatus(s string) string {
	lower := strings.ToLower(strings.TrimSpace(s))
	switch lower {
	case "publish", "published":
		return "publish"
	case "draft", "draf":
		return "draft"
	default:
		if lower == "" {
			return "draft"
		}
		return lower
	}
}

// ToResponse mengonversi PengumumanDetail ke PengumumanResponse.
func ToResponse(p PengumumanDetail) PengumumanResponse {
	st := p.Status
	if st == "" {
		st = "publish"
	}
	return PengumumanResponse{
		ID:            p.ID,
		Judul:         p.Judul,
		Isi:           p.Isi,
		Status:        st,
		LampiranURL:   p.LampiranURL,
		LampiranNama:  p.LampiranNama,
		DibuatOleh:    p.DibuatOleh,
		NamaPembuat:   p.NamaPembuat,
		TanggalTerbit: p.TanggalTerbit,
		TargetRole:    p.TargetRole,
	}
}

// ToResponses mengonversi slice PengumumanDetail ke slice PengumumanResponse.
func ToResponses(list []PengumumanDetail) []PengumumanResponse {
	res := make([]PengumumanResponse, len(list))
	for i, item := range list {
		res[i] = ToResponse(item)
	}
	return res
}
