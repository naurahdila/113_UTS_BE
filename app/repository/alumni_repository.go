package repository

import (
	"alumni/app/models"
	"alumni/database"
	"database/sql"
	"fmt"
	"time"
)

func GetAllAlumni() ([]models.Alumni, error) {
	rows, err := database.DB.Query(`SELECT id, nim, nama, jurusan, angkatan, tahun_lulus, email, no_telepon, alamat, created_at, updated_at FROM alumni ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []models.Alumni
	for rows.Next() {
		var a models.Alumni
		if err := rows.Scan(&a.ID, &a.NIM, &a.Nama, &a.Jurusan, &a.Angkatan, &a.TahunLulus, &a.Email, &a.NoTelepon, &a.Alamat, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, err
		}
		result = append(result, a)
	}
	return result, nil
}

func GetAlumniByID(id string) (models.Alumni, error) {
	var a models.Alumni
	row := database.DB.QueryRow(`SELECT id, nim, nama, jurusan, angkatan, tahun_lulus, email, no_telepon, alamat, created_at, updated_at FROM alumni WHERE id=$1`, id)
	err := row.Scan(&a.ID, &a.NIM, &a.Nama, &a.Jurusan, &a.Angkatan, &a.TahunLulus, &a.Email, &a.NoTelepon, &a.Alamat, &a.CreatedAt, &a.UpdatedAt)
	return a, err
}

func GetAlumniByUserID(userID int) (*models.Alumni, error) {
    var a models.Alumni
    err := database.DB.QueryRow(
        `SELECT id, nim, nama, jurusan, tahun_lulus, user_id FROM alumni WHERE user_id=$1`,
        userID,
    ).Scan(&a.ID, &a.NIM, &a.Nama, &a.Jurusan, &a.TahunLulus, &a.UserID)

    if err != nil {
        return nil, err
    }
    return &a, nil
}

func CreateAlumni(req models.CreateAlumniRequest) (int, error) {
	var id int
	err := database.DB.QueryRow(
		`INSERT INTO alumni (nim, nama, jurusan, angkatan, tahun_lulus, email, no_telepon, alamat, created_at, updated_at, user_id) 
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10, $11) RETURNING id`,
		req.NIM, req.Nama, req.Jurusan, req.Angkatan, req.TahunLulus, req.Email, req.NoTelepon, req.Alamat, time.Now(), time.Now(), req.UserID,
	).Scan(&id)
	return id, err
}

func UpdateAlumni(id string, req models.UpdateAlumniRequest) (int64, error) {
	result, err := database.DB.Exec(
		`UPDATE alumni SET nama=$1, jurusan=$2, angkatan=$3, tahun_lulus=$4, email=$5, no_telepon=$6, alamat=$7, updated_at=$8 WHERE id=$9`,
		req.Nama, req.Jurusan, req.Angkatan, req.TahunLulus, req.Email, req.NoTelepon, req.Alamat, time.Now(), id,
	)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

func DeleteAlumni(id string) (int64, error) {
	result, err := database.DB.Exec("DELETE FROM alumni WHERE id=$1", id)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

func GetAlumniByGajiRange(min, max int) ([]models.AlumniPekerjaan, error) {
	query := `
    SELECT a.nama, a.tahun_lulus, p.posisi_jabatan, p.bidang_industri, p.gaji_range
    FROM alumni a
    JOIN pekerjaan_alumni p ON a.id = p.alumni_id
    WHERE (regexp_replace(split_part(p.gaji_range, '-', 1), '[^0-9]', '', 'g')::int * 1000000) >= $1
      AND (regexp_replace(split_part(p.gaji_range, '-', 2), '[^0-9]', '', 'g')::int * 1000000) <= $2
`

	rows, err := database.DB.Query(query, min, max)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []models.AlumniPekerjaan
	for rows.Next() {
		var ap models.AlumniPekerjaan
		if err := rows.Scan(&ap.Nama, &ap.TahunLulus, &ap.PosisiJabatan, &ap.BidangIndustri, &ap.GajiRange); err != nil {
			return nil, err
		}
		result = append(result, ap)
	}

	return result, nil
}

func GetAlumniRepo(search, sortBy, order string, limit, offset int)([]models.AlumniPekerjaan, error){
	baseQuery := fmt.Sprintf(
		`SELECT a.nama, a.tahun_lulus, p.posisi_jabatan, p.bidang_industri, p.gaji_range
		FROM alumni a
		JOIN pekerjaan_alumni p ON a.id = p.alumni_id
		WHERE a.nama ILike $1 OR p.posisi_jabatan ILIKE $1 ORDER BY %s %s`, sortBy, order)
		
	var rows *sql.Rows
	var err error

	if limit >0 {
		rows, err = database.DB.Query(baseQuery+`LIMIT $2 OFFSET $3`, "%"+search+"%", limit, offset)
	} else {
		rows, err = database.DB.Query(baseQuery, "%"+search+"%")
	}

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []models.AlumniPekerjaan
	for rows.Next(){
		var ap models.AlumniPekerjaan
		if err := rows.Scan(&ap.Nama, &ap.TahunLulus, &ap.PosisiJabatan, &ap.BidangIndustri, &ap.GajiRange); err != nil {
			return nil, err
		}
		result = append(result, ap)
	}
	return result, nil
}

func CountAlumniRepo(search string) (int, error){
	var total int 
	err := database.DB.QueryRow(
		`SELECT COUNT(*)
		FROM alumni a
		JOIN pekerjaan_alumni p ON a.id = p.alumni_id
		WHERE a.nama ILIKE $1 OR p.posisi_jabatan ILIKE $1`, "%"+search+"%").Scan(&total)
		return total, err
}

func GetTwoJobs() ([]models.GetTwoJobs, error) {
	rows, err := database.DB.Query(
		`SELECT a.id, a.nim, a.nama
		 FROM alumni a
		 JOIN pekerjaan_alumni p ON a.id = p.alumni_id
		 GROUP BY a.id, a.nim, a.nama
		 HAVING COUNT(p.id) = 2`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var alumniList []models.GetTwoJobs
	for rows.Next() {
		var a models.GetTwoJobs
		if err := rows.Scan(&a.ID, &a.NIM, &a.Nama); 
		err != nil {
			return nil, err
		}
		alumniList = append(alumniList, a)
	}
	return alumniList, nil
}
