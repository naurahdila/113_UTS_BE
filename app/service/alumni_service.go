package service

import (
	"alumni/app/models"
	"alumni/app/repository"
	"alumni/database"
	"database/sql"
	"fmt"
	"strconv"
	"log"
	"strings"

	"github.com/gofiber/fiber/v2"
)

func GetAllAlumni(c *fiber.Ctx) error {
	data, err := repository.GetAllAlumni()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "Gagal mengambil data",
		})
	}
	return c.JSON(fiber.Map{
		"success": true,
		"data":    data,
	})
}

func GetAlumniByID(c *fiber.Ctx) error {
	id := c.Params("id")
	data, err := repository.GetAlumniByID(id)
	if err != nil {
		if err == sql.ErrNoRows {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"success": false,
				"error":   "Alumni tidak ditemukan",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "Terjadi kesalahan server",
		})
	}
	return c.JSON(fiber.Map{
		"success": true,
		"data":    data,
	})
}

func Jumlah(c *fiber.Ctx) error {
	var count int
	err := database.DB.QueryRow("SELECT COUNT(*) FROM alumni WHERE tahun_lulus = 2027").Scan(&count)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "Gagal menghitung data alumni",
		})
	}
	return c.JSON(fiber.Map{
		"success": true,
		"jumlah":  count,
	})
}

func CreateAlumni(c *fiber.Ctx) error {
	var req models.CreateAlumniRequest

	if err := c.BodyParser(&req); err != nil {
		fmt.Println("[DEBUG] BodyParser error:", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "Request tidak valid",
		})
	}

	id, err := repository.CreateAlumni(req)
	if err != nil {
		fmt.Println("[DEBUG] DB error:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "Gagal menambahkan alumni",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"id":      id,
	})
}

func UpdateAlumni(c *fiber.Ctx) error {
	id := c.Params("id")
	var req models.UpdateAlumniRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "Request tidak valid",
		})
	}

	rows, err := repository.UpdateAlumni(id, req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "Gagal update data",
		})
	}
	if rows == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"error":   "Alumni tidak ditemukan",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
	})
}

func DeleteAlumni(c *fiber.Ctx) error {
	id := c.Params("id")

	rows, err := repository.DeleteAlumni(id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "Gagal menghapus data",
		})
	}
	if rows == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"error":   "Alumni tidak ditemukan",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
	})
}

func GetAlumniByGajiRange(c *fiber.Ctx) error {
    min, err := strconv.Atoi(c.Query("min"))
    if err != nil {
        return c.Status(400).JSON(fiber.Map{
            "error":   "Parameter 'min' harus angka",
            "success": false,
        })
    }

    max, err := strconv.Atoi(c.Query("max"))
    if err != nil {
        return c.Status(400).JSON(fiber.Map{
            "error":   "Parameter 'max' harus angka",
            "success": false,
        })
    }

    alumni, err := repository.GetAlumniByGajiRange(min, max)
    if err != nil {
        log.Printf("[ERROR] GetAlumniByGajiRange: %v", err)
        return c.Status(500).JSON(fiber.Map{
            "error":   fmt.Sprintf("Server error: %v", err),
            "success": false,
        })
    }

    return c.JSON(fiber.Map{
        "success": true,
        "data":    alumni,
    })
}

func GetAlumniPagination(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limitStr := c.Query("limit","")
	sortBy := c.Query("sortBy","a.nama")
	order := c.Query("order", "asc")
	search := c.Query ("search", "")

	limit := -1
	if limitStr != ""{
		limit, _=strconv.Atoi(limitStr)
	}

	offset := 0
    if limit > 0 {
        offset = (page - 1) * limit
    }

	allowedSort := map[string]bool{
        "a.nama": true, "a.tahun_lulus": true,
        "p.posisi_jabatan": true, "p.bidang_industri": true, "p.gaji_range": true,
    }

    if !allowedSort[sortBy] {
        sortBy = "a.nama"
    }

    if strings.ToLower(order) != "desc" {
        order = "asc"
    }

	alumni, err := repository.GetAlumniRepo(search, sortBy, order, limit, offset)
    if err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }

    total, err := repository.CountAlumniRepo(search)
    if err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }

	pages := 1
    if limit > 0 {
        pages = (total + limit - 1) / limit
    }

    response := models.AlumniResponse{
        Data: alumni,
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

func GetTwoJobs(c *fiber.Ctx) error {
	alumni, err := repository.GetTwoJobs()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	return c.JSON(alumni)
}
