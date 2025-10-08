package route

import (
	"alumni/app/service"
	"alumni/middleware"
	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App) {
	// =======================
	// Middleware global
	// =======================
	app.Use(middleware.Logger())

	// =======================
	// Auth routes (public)
	// =======================
	auth := app.Group("/auth")
	auth.Post("/login", service.Login)
	auth.Post("/register", service.Register)

	// =======================
	// Alumni routes (login required)
	// =======================
	alumni := app.Group("/alumni", middleware.AuthMiddleware())

	// GET → User & Admin
	alumni.Get("/", service.GetAllAlumni)
	alumni.Get("/jumlah", service.Jumlah)
	alumni.Get("/:id", service.GetAlumniByID)

	// POST, PUT, DELETE → Admin only
	alumni.Post("/", middleware.AdminOnly(), service.CreateAlumni)
	alumni.Put("/:id", middleware.AdminOnly(), service.UpdateAlumni)
	alumni.Delete("/:id", middleware.AdminOnly(), service.DeleteAlumni)

	// =======================
	// Pekerjaan routes (login required)
	// =======================
	pekerjaan := app.Group("/pekerjaan", middleware.AuthMiddleware())

	// GET → User & Admin
	pekerjaan.Get("/trash", service.GetDeletePekerjaan)

	pekerjaan.Get("/", service.GetAllPekerjaan)
	pekerjaan.Get("/:id", service.GetPekerjaanByID)
	pekerjaan.Get("/alumni/:alumni_id", service.GetPekerjaanByAlumniID)

	// POST, PUT, DELETE → Admin only
	pekerjaan.Post("/", middleware.AdminOnly(), service.CreatePekerjaan)
	pekerjaan.Put("/:id", middleware.AdminOnly(), service.UpdatePekerjaan)
	pekerjaan.Delete("/:id", middleware.AdminOnly(), service.DeletePekerjaan)

	pekerjaan.Delete("/:id/soft", service.SoftDeletePekerjaanUser)
	pekerjaan.Put("/:id/restore", service.RestorePekerjaanUser)
	pekerjaan.Delete("/:id/hard", service.HardDeletePekerjaan)

	report := app.Group("/report", middleware.AuthMiddleware())
	report.Get("/alumni-by-gaji", service.GetAlumniByGajiRange)
	report.Get("/alumni", service.GetAlumniPagination)
	report.Get("/pekerjaan", service.GetPekerjaanPagination)
	report.Get("/alumnitwojobs",service.GetTwoJobs)
}
