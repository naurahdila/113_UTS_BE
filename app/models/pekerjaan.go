package models

import "time"

type Pekerjaan struct {
	ID              uint       `json:"id" gorm:"primaryKey;column:id"`
	AlumniID        uint       `json:"alumni_id" gorm:"not null;column:alumni_id"`
	NamaPerusahaan  string     `json:"nama_perusahaan" gorm:"not null;column:nama_perusahaan"`
	Posisi          string     `json:"posisi_jabatan" gorm:"not null;column:posisi_jabatan"`
	BidangIndustri  string     `json:"bidang_industri" gorm:"column:bidang_industri"`
	LokasiKerja     string     `json:"lokasi_kerja" gorm:"not null;column:lokasi_kerja"`
	GajiRange       string     `json:"gaji_range" gorm:"column:gaji_range"`
	GajiMin         int64      `json:"gaji_min"`
	GajiMax         int64      `json:"gaji_max"`
	TanggalMulai    time.Time  `json:"tanggal_mulai" gorm:"not null;column:tanggal_mulai_kerja"`
	TanggalSelesai  *time.Time `json:"tanggal_selesai" gorm:"column:tanggal_selesai_kerja"`
	StatusPekerjaan string     `json:"status_pekerjaan" gorm:"column:status_pekerjaan"`
	Deskripsi       string     `json:"deskripsi" gorm:"column:deskripsi"`
	CreatedAt       time.Time  `json:"created_at" gorm:"column:created_at"`
	UpdatedAt       time.Time  `json:"updated_at" gorm:"column:updated_at"`
	DeletedAt  		*time.Time `json:"deleted_at"`
    DeletedBy       *int  		`json:"deleted_by"`
	IsDelete      	bool   		`json:"is_delete"`

	Alumni Alumni `json:"alumni" gorm:"foreignKey:AlumniID;references:ID"`
}

func (Pekerjaan) TableName() string {
	return "pekerjaan_alumni"
}

type CreatePekerjaanRequest struct {
	AlumniID        uint       `json:"alumni_id"`
	NamaPerusahaan  string     `json:"nama_perusahaan"`
	Posisi          string     `json:"posisi_jabatan"`
	BidangIndustri  string     `json:"bidang_industri"`
	LokasiKerja     string     `json:"lokasi_kerja"`
	GajiRange       string     `json:"gaji_range"`
	TanggalMulai    time.Time  `json:"tanggal_mulai"`
	TanggalSelesai  *time.Time `json:"tanggal_selesai"`
	StatusPekerjaan string     `json:"status_pekerjaan"`
	Deskripsi       string     `json:"deskripsi"`
}
