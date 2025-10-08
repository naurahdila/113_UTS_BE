package models

import "time"

type Alumni struct {
    ID         int       `json:"id"`
    NIM        string    `json:"nim"`
    Nama       string    `json:"nama"`
    Jurusan    string    `json:"jurusan"`
    Angkatan   int       `json:"angkatan"`
    TahunLulus int       `json:"tahun_lulus"`
    Email      string    `json:"email"`
    NoTelepon  string    `json:"no_telepon"`
    Alamat     string    `json:"alamat"`
    CreatedAt  time.Time `json:"created_at"`
    UpdatedAt  time.Time `json:"updated_at"`
    UserID     int       `json:"id"`
    DeletedAt  *time.Time `json:"deleted_at"`
    DeletedBy       *int  `json:"deleted_by"`
}

type CreateAlumniRequest struct {
    NIM        string `json:"nim"`
    Nama       string `json:"nama"`
    Jurusan    string `json:"jurusan"`
    Angkatan   int    `json:"angkatan"`
    TahunLulus int    `json:"tahun_lulus"`
    Email      string `json:"email"`
    NoTelepon  string `json:"no_telepon"`
    Alamat     string `json:"alamat"`
    UserID     int    `json:"user_id"`
}

type UpdateAlumniRequest struct {
    Nama       string `json:"nama"`
    Jurusan    string `json:"jurusan"`
    Angkatan   int    `json:"angkatan"`
    TahunLulus int    `json:"tahun_lulus"`
    Email      string `json:"email"`
    NoTelepon  string `json:"no_telepon"`
    Alamat     string `json:"alamat"`
}

type AlumniData struct {
    Nama            string  `json:"nama"`
    TahunLulus      int     `json:"tahun_lulus"`
    PosisiJabatan   string  `json:"posisi_jabatan"`
    BidangIndustri  string  `json:"bidang_industri"`
}

type AlumniPekerjaan struct {
    Nama           string `json:"nama"`
    TahunLulus     int    `json:"tahun_lulus"`
    PosisiJabatan  string `json:"posisi_jabatan"`
    BidangIndustri string `json:"bidang_industri"`
    GajiRange      string `json:"gaji_range"`
}

type GetTwoJobs struct {
    ID         int       `json:"id"`
    NIM        string    `json:"nim"`
    Nama       string    `json:"nama"`
}