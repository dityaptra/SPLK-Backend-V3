package pengaturan

import "time"

// UpdatePengaturanRequest adalah DTO request untuk PUT /pengaturan dan PUT /pengaturan/magang.
type UpdatePengaturanRequest struct {
	JenisProgram     string `json:"jenis_program,omitempty"`
	UsernameEmail    string `json:"username_email" binding:"required,email,max=150"`
	PasswordEmail    string `json:"password_email,omitempty"`
	IsiPesanEmail    string `json:"isi_pesan_email" binding:"required"`
	BatasInputJurnal string `json:"batas_input_jurnal" binding:"required"`
}

// PengaturanResponse adalah DTO response untuk pengaturan sistem tanpa membocorkan password SMTP mentah.
type PengaturanResponse struct {
	ID               int       `json:"id"`
	JenisProgram     string    `json:"jenis_program"`
	UsernameEmail    string    `json:"username_email"`
	HasPasswordEmail bool      `json:"has_password_email"`
	IsiPesanEmail    string    `json:"isi_pesan_email"`
	BatasInputJurnal string    `json:"batas_input_jurnal"`
	UpdatedBy        *int      `json:"updated_by,omitempty"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// ToResponse mengonversi model PengaturanSistem ke PengaturanResponse.
func ToResponse(p PengaturanSistem) PengaturanResponse {
	return PengaturanResponse{
		ID:               p.ID,
		JenisProgram:     p.JenisProgram,
		UsernameEmail:    p.UsernameEmail,
		HasPasswordEmail: p.PasswordEmail != "",
		IsiPesanEmail:    p.IsiPesanEmail,
		BatasInputJurnal: p.BatasInputJurnal,
		UpdatedBy:        p.UpdatedBy,
		UpdatedAt:        p.UpdatedAt,
	}
}
