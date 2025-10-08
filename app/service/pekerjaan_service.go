package service

import (
	"alumni/app/models"
	"alumni/app/repository"
	"fmt"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
)

func GetAllPekerjaan(c *fiber.Ctx) error {
	data, err := repository.GetAllPekerjaan()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal mengambil data"})
	}
	return c.JSON(data)
}

func GetPekerjaanByID(c *fiber.Ctx) error {
	// Ambil param ID
	idParam := c.Params("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "ID tidak valid"})
	}

	// Panggil repository
	data, err := repository.GetPekerjaanByID(id)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Pekerjaan tidak ditemukan"})
	}
	return c.JSON(data)
}

func GetPekerjaanByAlumniID(c *fiber.Ctx) error {
	alumniParam := c.Params("alumni_id")
	alumniID, err := strconv.Atoi(alumniParam)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Alumni ID tidak valid"})
	}

	data, err := repository.GetPekerjaanByAlumniID(alumniID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal mengambil data"})
	}
	return c.JSON(data)
}

func CreatePekerjaan(c *fiber.Ctx) error {
	var req models.CreatePekerjaanRequest

	if err := c.BodyParser(&req); err != nil {
		fmt.Println("[DEBUG] BodyParser error:", err)
		return c.Status(400).JSON(fiber.Map{"error": "Request tidak valid"})
	}

	fmt.Printf("[DEBUG] Request Pekerjaan diterima: %+v\n", req)

	id, err := repository.CreatePekerjaan(req)
	if err != nil {
		fmt.Println("[DEBUG] DB error:", err)
		return c.Status(500).JSON(fiber.Map{"error": "Gagal menambahkan pekerjaan"})
	}

	fmt.Println("[DEBUG] Pekerjaan berhasil dibuat dengan ID:", id)

	return c.Status(201).JSON(fiber.Map{
		"success": true,
		"id":      id,
	})
}

func UpdatePekerjaan(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "ID tidak valid"})
	}

	var req models.CreatePekerjaanRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Request tidak valid"})
	}
	rows, err := repository.UpdatePekerjaan(id, req)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal update data"})
	}
	if rows == 0 {
		return c.Status(404).JSON(fiber.Map{"error": "Pekerjaan tidak ditemukan"})
	}
	return c.JSON(fiber.Map{"success": true})
}

func DeletePekerjaan(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "ID tidak valid"})
	}

	rows, err := repository.DeletePekerjaan(id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal menghapus data"})
	}
	if rows == 0 {
		return c.Status(404).JSON(fiber.Map{"error": "Pekerjaan tidak ditemukan"})
	}
	return c.JSON(fiber.Map{"success": true})
}

func GetPekerjaanPagination(c *fiber.Ctx) error {
    page, _ := strconv.Atoi(c.Query("page", "1"))
    limitStr := c.Query("limit", "")
    sortBy := c.Query("sortBy", "id")
    order := c.Query("order", "asc")
    search := c.Query("search", "")

    // default: no limit
    limit := -1
    if limitStr != "" {
        limit, _ = strconv.Atoi(limitStr)
    }

    offset := 0
    if limit > 0 {
        offset = (page - 1) * limit
    }

    // whitelist untuk keamanan
    allowedSort := map[string]bool{
        "id": true, "nama_perusahaan": true, "posisi_jabatan": true,
        "bidang_industri": true, "lokasi_kerja": true, "gaji_range": true,
        "tanggal_mulai_kerja": true, "status_pekerjaan": true,
    }
    if !allowedSort[sortBy] {
        sortBy = "id"
    }
    if strings.ToLower(order) != "desc" {
        order = "asc"
    }

    pekerjaan, err := repository.GetPekerjaanRepo(search, sortBy, order, limit, offset)
    if err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }

    total, _ := repository.CountPekerjaanRepo(search)
    pages := 1
    if limit > 0 {
        pages = (total + limit - 1) / limit
    }

    response := models.PekerjaanResponse{
        Data: pekerjaan,
        Meta: models.MetaInfo{
            Page:   page,
            Limit:  limit,
            Total:  total,
            Pages:  pages,
            SortBy: sortBy,
            Order:  order,
            Search: search,
        },
    }

    return c.JSON(response)
}

func SoftDeletePekerjaanUser(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "ID tidak valid",
		})
	}

	userIDVal := c.Locals("user_id")
	roleVal := c.Locals("role")

	if userIDVal == nil || roleVal == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized: user_id atau role tidak ditemukan di context",
		})
	}

	var userID int
	switch v := userIDVal.(type) {
	case int:
		userID = v
	case float64:
		userID = int(v)
	case string:
		userID, err = strconv.Atoi(v)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Gagal mengonversi user_id dari token",
			})
		}
	default:
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Tipe data user_id tidak dikenali",
		})
	}

	role, ok := roleVal.(string)
	if !ok {
		role = fmt.Sprintf("%v", roleVal)
	}

	// --- Jalankan logika soft delete ---
	err = SoftDeletePekerjaan(role, id, userID)
	if err != nil {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Pekerjaan berhasil dihapus (soft delete)",
	})
}

func SoftDeletePekerjaan(role string, pekerjaanID, userID int) error {
	if role == "admin" {
		return repository.SoftDeleteByAdmin(pekerjaanID, userID)
	}

	rows, err := repository.SoftDeleteByUser(pekerjaanID, userID)
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("anda tidak memiliki izin untuk menghapus pekerjaan ini atau data sudah dihapus")
	}
	return nil
}

func HardDeletePekerjaan(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "ID tidak valid",
		})
	}

	userIDVal := c.Locals("user_id")
	roleVal := c.Locals("role")

	if userIDVal == nil || roleVal == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized: user_id atau role tidak ditemukan di context",
		})
	}

	var userID int
	switch v := userIDVal.(type) {
	case int:
		userID = v
	case float64:
		userID = int(v)
	case string:
		userID, err = strconv.Atoi(v)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Gagal mengonversi user_id dari token",
			})
		}
	default:
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Tipe data user_id tidak dikenali",
		})
	}

	role, ok := roleVal.(string)
	if !ok {
		role = fmt.Sprintf("%v", roleVal)
	}

	// --- Jalankan logika hard delete ---
	err = HardDeleteLogic(role, id, userID)
	if err != nil {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Pekerjaan berhasil dihapus secara permanen (hard delete)",
	})
}

func HardDeleteLogic(role string, pekerjaanID, userID int) error {
	if role == "admin" {
		return repository.HardDeleteByAdmin(pekerjaanID)
	}

	rows, err := repository.HardDeleteByUser(pekerjaanID, userID)
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("anda tidak memiliki izin untuk menghapus pekerjaan ini atau data tidak ditemukan")
	}
	return nil
}

func GetDeletePekerjaan(c *fiber.Ctx) error {
	roleVal := c.Locals("role")
	userIDVal := c.Locals("user_id")

	if roleVal == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized: role tidak ditemukan",
		})
	}

	role := fmt.Sprintf("%v", roleVal)
	var userID int
	if userIDVal != nil {
		switch v := userIDVal.(type) {
		case int:
			userID = v
		case float64:
			userID = int(v)
		case string:
			idConv, _ := strconv.Atoi(v)
			userID = idConv
		}
	}

	var data []models.Pekerjaan
	var err error

	if role == "admin" {
		data, err = repository.GetDeletePekerjaanAdmin()
	} else {
		data, err = repository.GetDeletePekerjaanUser(userID)
	}

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    data,
	})
}


func RestorePekerjaanUser(c *fiber.Ctx) error {
    idStr := c.Params("id")
    id, err := strconv.Atoi(idStr)
    if err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
            "error": "ID tidak valid",
        })
    }

    UserIDVal := c.Locals("user_id")
    roleVal := c.Locals("role")

    if UserIDVal == nil || roleVal == nil {
        return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
            "error" : "user_id atau role tidak ditemukan",
        })
    }

        userID, ok := UserIDVal.(int)
    if !ok {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
            "error": "Format user_id tidak valid",
        })
    }

    role, ok := roleVal.(string)
    if !ok {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
            "error": "Format role tidak valid",
        })
    }

    err = RestorePekerjaan(role, id, userID)
    if err != nil {
        return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
            "error": err.Error(),
        })
    }

    return c.Status(fiber.StatusOK).JSON(fiber.Map{
        "message": "Pekerjaan berhasil direstore",
    })
}

func RestorePekerjaan(role string, pekerjaanID, userID int) error {
    if role == "admin" {
        return repository.RestoreByAdmin(pekerjaanID, userID)
    } else {
        rows, err := repository.RestoreByUser(pekerjaanID, userID)
        if err != nil {
            return err
        }
        if rows == 0 {
            return fmt.Errorf("anda tidak memiliki izin untuk merestore pekerjaan ini atau data sudah aktif")
        }
    }
    return nil
}

