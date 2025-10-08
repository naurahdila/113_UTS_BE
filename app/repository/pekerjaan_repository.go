package repository

import (
	"alumni/app/models"
	"alumni/database"
	"database/sql"
	"fmt"
	"time"

)

// Ambil semua pekerjaan
func GetAllPekerjaan() ([]models.Pekerjaan, error) {
	rows, err := database.DB.Query(`
        SELECT id, alumni_id, nama_perusahaan, posisi_jabatan, bidang_industri, 
               lokasi_kerja, gaji_range, tanggal_mulai_kerja, tanggal_selesai_kerja, 
               status_pekerjaan, deskripsi, created_at, updated_at 
        FROM pekerjaan_alumni
		WHERE is_delete = false`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []models.Pekerjaan
	for rows.Next() {
		var p models.Pekerjaan
		if err := rows.Scan(&p.ID, &p.AlumniID, &p.NamaPerusahaan, &p.Posisi,
			&p.BidangIndustri, &p.LokasiKerja, &p.GajiRange, &p.TanggalMulai,
			&p.TanggalSelesai, &p.StatusPekerjaan, &p.Deskripsi,
			&p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		result = append(result, p)
	}
	return result, nil
}

// Ambil pekerjaan by ID
func GetPekerjaanByID(id int) (models.Pekerjaan, error) {
	var p models.Pekerjaan
	row := database.DB.QueryRow(`
        SELECT id, alumni_id, nama_perusahaan, posisi_jabatan, bidang_industri, 
               lokasi_kerja, gaji_range, tanggal_mulai_kerja, tanggal_selesai_kerja, 
               status_pekerjaan, deskripsi_pekerjaan, created_at, updated_at 
        FROM pekerjaan_alumni WHERE id=$1 AND is_delete = false`, id)

	err := row.Scan(&p.ID, &p.AlumniID, &p.NamaPerusahaan, &p.Posisi,
		&p.BidangIndustri, &p.LokasiKerja, &p.GajiRange, &p.TanggalMulai,
		&p.TanggalSelesai, &p.StatusPekerjaan, &p.Deskripsi,
		&p.CreatedAt, &p.UpdatedAt)

	return p, err
}

// Ambil pekerjaan berdasarkan alumni_id
func GetPekerjaanByAlumniID(alumniID int) ([]models.Pekerjaan, error) {
	rows, err := database.DB.Query(`
        SELECT id, alumni_id, nama_perusahaan, posisi_jabatan, bidang_industri, 
               lokasi_kerja, gaji_range, tanggal_mulai_kerja, tanggal_selesai_kerja, 
               status_pekerjaan, deskripsi_pekerjaan, created_at, updated_at 
        FROM pekerjaan_alumni WHERE alumni_id=$1`, alumniID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []models.Pekerjaan
	for rows.Next() {
		var p models.Pekerjaan
		if err := rows.Scan(&p.ID, &p.AlumniID, &p.NamaPerusahaan, &p.Posisi,
			&p.BidangIndustri, &p.LokasiKerja, &p.GajiRange, &p.TanggalMulai,
			&p.TanggalSelesai, &p.StatusPekerjaan, &p.Deskripsi,
			&p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		result = append(result, p)
	}
	return result, nil
}

func CreatePekerjaan(req models.CreatePekerjaanRequest) (int, error) {
	var id int
	err := database.DB.QueryRow(`
        INSERT INTO pekerjaan_alumni 
        (alumni_id, nama_perusahaan, posisi_jabatan, bidang_industri, lokasi_kerja, 
         gaji_range, tanggal_mulai_kerja, tanggal_selesai_kerja, status_pekerjaan, deskripsi_pekerjaan, created_at, updated_at)
        VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10, NOW(), NOW()) RETURNING id`,
		req.AlumniID, req.NamaPerusahaan, req.Posisi, req.BidangIndustri,
		req.LokasiKerja, req.GajiRange, req.TanggalMulai, req.TanggalSelesai,
		req.StatusPekerjaan, req.Deskripsi).Scan(&id)
	return id, err
}

// UPDATE pekerjaan
func UpdatePekerjaan(id int, req models.CreatePekerjaanRequest) (int64, error) {
	result, err := database.DB.Exec(`
        UPDATE pekerjaan_alumni SET 
            alumni_id=$1, nama_perusahaan=$2, posisi_jabatan=$3, bidang_industri=$4, 
            lokasi_kerja=$5, gaji_range=$6, tanggal_mulai_kerja=$7, tanggal_selesai_kerja=$8, 
            status_pekerjaan=$9, deskripsi_pekerjaan=$10, updated_at=NOW()
        WHERE id=$11`,
		req.AlumniID, req.NamaPerusahaan, req.Posisi, req.BidangIndustri,
		req.LokasiKerja, req.GajiRange, req.TanggalMulai, req.TanggalSelesai,
		req.StatusPekerjaan, req.Deskripsi, id)

	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

// DELETE pekerjaan
func DeletePekerjaan(id int) (int64, error) {
	result, err := database.DB.Exec(`DELETE FROM pekerjaan_alumni WHERE id=$1`, id)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

func GetPekerjaanRepo(search, sortBy, order string, limit, offset int) ([]models.Pekerjaan, error) {
	baseQuery := fmt.Sprintf(`
        SELECT id, alumni_id, nama_perusahaan, posisi_jabatan, bidang_industri, 
               lokasi_kerja, gaji_range, tanggal_mulai_kerja, tanggal_selesai_kerja, 
               status_pekerjaan, deskripsi_pekerjaan, created_at, updated_at
        FROM pekerjaan_alumni
        WHERE nama_perusahaan ILIKE $1 
           OR posisi_jabatan ILIKE $1 
           OR bidang_industri ILIKE $1
        ORDER BY %s %s
    `, sortBy, order)

	var rows *sql.Rows
	var err error

	if limit > 0 {
		rows, err = database.DB.Query(baseQuery+` LIMIT $2 OFFSET $3`, "%"+search+"%", limit, offset)
	} else {
		rows, err = database.DB.Query(baseQuery, "%"+search+"%")
	}

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []models.Pekerjaan
	for rows.Next() {
		var p models.Pekerjaan
		if err := rows.Scan(
			&p.ID, &p.AlumniID, &p.NamaPerusahaan, &p.Posisi,
			&p.BidangIndustri, &p.LokasiKerja, &p.GajiRange,
			&p.TanggalMulai, &p.TanggalSelesai, &p.StatusPekerjaan,
			&p.Deskripsi, &p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, err
		}
		result = append(result, p)
	}
	return result, nil
}

func CountPekerjaanRepo(search string) (int, error) {
	var total int
	err := database.DB.QueryRow(`
        SELECT COUNT(*) 
        FROM pekerjaan_alumni
        WHERE nama_perusahaan ILIKE $1 
           OR posisi_jabatan ILIKE $1 
           OR bidang_industri ILIKE $1
    `, "%"+search+"%").Scan(&total)

	if err != nil {
		return 0, err
	}
	return total, nil
}

func SoftDeleteByAdmin(pekerjaanID, adminID int) error {
	now := time.Now()
	_, err := database.DB.Exec(`
		UPDATE pekerjaan_alumni
		SET is_delete = TRUE,
		    deleted_at = $1,
		    deleted_by = $2
		WHERE id = $3
		  AND is_delete = FALSE
	`, now, adminID, pekerjaanID)
	return err
}

func SoftDeleteByUser(pekerjaanID, userID int) (int64, error) {
	now := time.Now()
	res, err := database.DB.Exec(`
		UPDATE pekerjaan_alumni AS pa
		SET is_delete = TRUE,
		    deleted_at = $1,
		    deleted_by = $2
		FROM alumni AS a
		WHERE pa.alumni_id = a.id
		  AND a.user_id = $2
		  AND pa.id = $3
		  AND pa.is_delete = FALSE
	`, now, userID, pekerjaanID)

	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func HardDeleteByAdmin(pekerjaanID int) error {
	_, err := database.DB.Exec(`
		DELETE FROM pekerjaan_alumni
		WHERE id = $1
	`, pekerjaanID)
	return err
}

func HardDeleteByUser(pekerjaanID, userID int) (int64, error) {
	res, err := database.DB.Exec(`
		DELETE FROM pekerjaan_alumni AS pa
		USING alumni AS a
		WHERE pa.alumni_id = a.id
		  AND a.user_id = $2
		  AND pa.id = $1
	`, pekerjaanID, userID)

	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func GetDeletePekerjaanAdmin() ([]models.Pekerjaan, error) {
	rows, err := database.DB.Query(`
        SELECT id, alumni_id, nama_perusahaan, posisi_jabatan, bidang_industri, lokasi_kerja, gaji_range,
               tanggal_mulai_kerja, tanggal_selesai_kerja, status_pekerjaan, deskripsi_pekerjaan,
               is_delete, deleted_by, deleted_at, created_at, updated_at
        FROM pekerjaan_alumni
        WHERE is_delete = TRUE
        ORDER BY deleted_at DESC
    `)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.Pekerjaan
	for rows.Next() {
		var p models.Pekerjaan
		if err := rows.Scan(
			&p.ID, &p.AlumniID, &p.NamaPerusahaan, &p.Posisi, &p.BidangIndustri, &p.LokasiKerja,
			&p.GajiRange, &p.TanggalMulai, &p.TanggalSelesai, &p.StatusPekerjaan, &p.Deskripsi,
			&p.IsDelete, &p.DeletedBy, &p.DeletedAt, &p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, nil
}

func GetDeletePekerjaanUser(userID int) ([]models.Pekerjaan, error) {
	rows, err := database.DB.Query(`
        SELECT pa.id, pa.alumni_id, pa.nama_perusahaan, pa.posisi_jabatan, pa.bidang_industri, pa.lokasi_kerja, pa.gaji_range,
               pa.tanggal_mulai_kerja, pa.tanggal_selesai_kerja, pa.status_pekerjaan, pa.deskripsi_pekerjaan,
               pa.is_delete, pa.deleted_by, pa.deleted_at, pa.created_at, pa.updated_at
        FROM pekerjaan_alumni pa
        JOIN alumni a ON pa.alumni_id = a.id
        WHERE a.user_id = $1
          AND pa.is_delete = TRUE
        ORDER BY pa.deleted_at DESC
    `, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.Pekerjaan
	for rows.Next() {
		var p models.Pekerjaan
		if err := rows.Scan(
			&p.ID, &p.AlumniID, &p.NamaPerusahaan, &p.Posisi, &p.BidangIndustri, &p.LokasiKerja,
			&p.GajiRange, &p.TanggalMulai, &p.TanggalSelesai, &p.StatusPekerjaan, &p.Deskripsi,
			&p.IsDelete, &p.DeletedBy, &p.DeletedAt, &p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, nil
}


func RestoreByAdmin(pekerjaanID, adminID int) error {
    _, err := database.DB.Exec(`
        UPDATE pekerjaan_alumni
        SET is_delete = FALSE, deleted_at = NULL, deleted_by = NULL
        WHERE id = $1 AND is_delete = TRUE
    `, pekerjaanID)
    return err
}

func RestoreByUser(pekerjaanID, userID int) (int64, error) {
    res, err := database.DB.Exec(`
        UPDATE pekerjaan_alumni pa
        SET is_delete = FALSE, deleted_at = NULL, deleted_by = NULL
        FROM alumni a
        WHERE pa.alumni_id = a.id
        AND a.user_id = $1
        AND pa.id = $2
        AND pa.is_delete = TRUE
    `, userID, pekerjaanID)
    if err != nil {
        return 0, err
    }
    return res.RowsAffected()
}
