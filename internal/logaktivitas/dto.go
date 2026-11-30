// Package logaktivitas mengelola query dan tampilan riwayat audit log aktivitas sistem.
package logaktivitas

import "time"

// LogAktivitasResponse merepresentasikan satu baris riwayat aktivitas untuk output API.
type LogAktivitasResponse struct {
	ID           int       `json:"id"`
	IDUser       int       `json:"id_user"`
	NamaUser     string    `json:"nama_user"`
	IPUser       *string   `json:"ip_user,omitempty"`
	AgentBrowser *string   `json:"agent_browser,omitempty"`
	Action       string    `json:"action"`
	Status       bool      `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
}

// LogAktivitasFilter menampung kriteria filter pencarian log aktivitas.
type LogAktivitasFilter struct {
	IDUser    *int   `json:"id_user,omitempty"`
	Action    string `json:"action,omitempty"`
	Status    *bool  `json:"status,omitempty"`
	Search    string `json:"search,omitempty"`
	StartDate string `json:"start_date,omitempty"`
	EndDate   string `json:"end_date,omitempty"`
}
