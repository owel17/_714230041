package model

import "time"

// Startup represents the business incubation and startup data
type Startup struct {
	ID                 string    `json:"id" bson:"_id,omitempty"`
	NamaBisnis         string    `json:"nama_bisnis" bson:"nama_bisnis"`
	IdeBisnis          string    `json:"ide_bisnis" bson:"ide_bisnis"`
	Kategori           string    `json:"kategori" bson:"kategori"` // Teknologi, Kuliner, Jasa, Kreatif, dll
	AnggotaTim         []string  `json:"anggota_tim" bson:"anggota_tim"`
	Pendanaan          Pendanaan `json:"pendanaan" bson:"pendanaan"`
	ProgressMilestone  []Milestone `json:"progress_milestone" bson:"progress_milestone"`
	RiwayatMentoring   []Mentoring `json:"riwayat_mentoring" bson:"riwayat_mentoring"`
	Status             string    `json:"status" bson:"status"` // Ide, Pengembangan, Inkubasi, Lulus, Gagal
	CreatedAt          time.Time `json:"created_at" bson:"created_at"`
	UpdatedAt          time.Time `json:"updated_at" bson:"updated_at"`
}

// Pendanaan represents funding information
type Pendanaan struct {
	Diajukan      float64   `json:"diajukan" bson:"diajukan"`
	Diterima      float64   `json:"diterima" bson:"diterima"`
	SumberDana    string    `json:"sumber_dana" bson:"sumber_dana"`
	TanggalPengajuan time.Time `json:"tanggal_pengajuan" bson:"tanggal_pengajuan"`
	TanggalPenerimaan time.Time `json:"tanggal_penerimaan" bson:"tanggal_penerimaan"`
	Status        string    `json:"status" bson:"status"` // Pending, Disetujui, Ditolak
}

// Milestone represents progress milestones
type Milestone struct {
	Nama         string    `json:"nama" bson:"nama"`
	Deskripsi    string    `json:"deskripsi" bson:"deskripsi"`
	TargetDate   time.Time `json:"target_date" bson:"target_date"`
	Selesai      bool      `json:"selesai" bson:"selesai"`
	TanggalSelesai time.Time `json:"tanggal_selesai" bson:"tanggal_selesai"`
}

// Mentoring represents mentoring session records
type Mentoring struct {
	Tanggal      time.Time `json:"tanggal" bson:"tanggal"`
	Mentor       string    `json:"mentor" bson:"mentor"`
	Topik        string    `json:"topik" bson:"topik"`
	Catatan      string    `json:"catatan" bson:"catatan"`
	Status       string    `json:"status" bson:"status"` // Selesai, Pending
}
