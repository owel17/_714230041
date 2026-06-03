package model

import "time"

// Yudisium represents the academic graduation/judicium data
type Yudisium struct {
	ID                string    `json:"id" bson:"_id,omitempty"`
	NPM               string    `json:"npm" bson:"npm"`
	Nama              string    `json:"nama" bson:"nama"`
	SyaratBebasPustaka bool     `json:"syarat_bebas_pustaka" bson:"syarat_bebas_pustaka"`
	SyaratKeuangan    bool     `json:"syarat_keuangan" bson:"syarat_keuangan"`
	Status            string    `json:"status" bson:"status"` // Pending, Disetujui, Ditolak
	Predikat          string    `json:"predikat" bson:"predikat"` // Sangat Baik, Baik, Cukup, dll
	IPK               float64  `json:"ipk" bson:"ipk"`
	MasaStudi         string    `json:"masa_studi" bson:"masa_studi"` // Format: "X tahun Y bulan"
	CreatedAt         time.Time `json:"created_at" bson:"created_at"`
	UpdatedAt         time.Time `json:"updated_at" bson:"updated_at"`
}
