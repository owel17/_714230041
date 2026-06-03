package controller

import (
	"portal-informasi-akademik/helper"
	"portal-informasi-akademik/model"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// GetAllStartup - GET /startup - Ambil semua data startup
func GetAllStartup(c *fiber.Ctx) error {
	collection := "startup"
	
	data, err := helper.GetAllDoc(collection, bson.M{})
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"status":  "error",
			"message": "Gagal mengambil data startup: " + err.Error(),
		})
	}
	
	return c.JSON(fiber.Map{
		"status": "success",
		"data":   data,
	})
}

// GetStartupByID - GET /startup/:id - Detail profil startup
func GetStartupByID(c *fiber.Ctx) error {
	id := c.Params("id")
	collection := "startup"
	
	data, err := helper.GetOneDoc(collection, bson.M{"_id": id})
	if err != nil {
		return c.Status(404).JSON(fiber.Map{
			"status":  "error",
			"message": "Data startup tidak ditemukan untuk ID: " + id,
		})
	}
	
	return c.JSON(fiber.Map{
		"status": "success",
		"data":   data,
	})
}

// CreateStartup - POST /startup - Daftarkan ide bisnis/startup baru
func CreateStartup(c *fiber.Ctx) error {
	var startup model.Startup
	
	if err := c.BodyParser(&startup); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"status":  "error",
			"message": "Invalid request body: " + err.Error(),
		})
	}
	
	// Set default values
	startup.Status = "Ide"
	startup.CreatedAt = time.Now()
	startup.UpdatedAt = time.Now()
	
	// Initialize empty arrays if not provided
	if startup.AnggotaTim == nil {
		startup.AnggotaTim = []string{}
	}
	if startup.ProgressMilestone == nil {
		startup.ProgressMilestone = []model.Milestone{}
	}
	if startup.RiwayatMentoring == nil {
		startup.RiwayatMentoring = []model.Mentoring{}
	}
	
	// Validate required fields
	if startup.NamaBisnis == "" || startup.IdeBisnis == "" || startup.Kategori == "" {
		return c.Status(400).JSON(fiber.Map{
			"status":  "error",
			"message": "Nama Bisnis, Ide Bisnis, dan Kategori wajib diisi",
		})
	}
	
	collection := "startup"
	
	result, err := helper.InsertOneDoc(collection, startup)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"status":  "error",
			"message": "Gagal membuat startup: " + err.Error(),
		})
	}
	
	return c.Status(201).JSON(fiber.Map{
		"status": "success",
		"data":   result,
	})
}

// UpdateStartup - PUT /startup/:id - Update profil/progress startup
func UpdateStartup(c *fiber.Ctx) error {
	id := c.Params("id")
	
	var updateData struct {
		NamaBisnis        string              `json:"nama_bisnis"`
		IdeBisnis         string              `json:"ide_bisnis"`
		Kategori          string              `json:"kategori"`
		AnggotaTim        []string            `json:"anggota_tim"`
		ProgressMilestone []model.Milestone   `json:"progress_milestone"`
		Status            string              `json:"status"`
	}
	
	if err := c.BodyParser(&updateData); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"status":  "error",
			"message": "Invalid request body: " + err.Error(),
		})
	}
	
	collection := "startup"
	
	update := bson.M{
		"$set": bson.M{
			"updated_at": time.Now(),
		},
	}
	
	// Only update fields that are provided
	if updateData.NamaBisnis != "" {
		update["$set"].(bson.M)["nama_bisnis"] = updateData.NamaBisnis
	}
	if updateData.IdeBisnis != "" {
		update["$set"].(bson.M)["ide_bisnis"] = updateData.IdeBisnis
	}
	if updateData.Kategori != "" {
		update["$set"].(bson.M)["kategori"] = updateData.Kategori
	}
	if updateData.Status != "" {
		update["$set"].(bson.M)["status"] = updateData.Status
	}
	if updateData.AnggotaTim != nil {
		update["$set"].(bson.M)["anggota_tim"] = updateData.AnggotaTim
	}
	if updateData.ProgressMilestone != nil {
		update["$set"].(bson.M)["progress_milestone"] = updateData.ProgressMilestone
	}
	
	result, err := helper.UpdateDoc(collection, bson.M{"_id": id}, update)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"status":  "error",
			"message": "Gagal update data startup: " + err.Error(),
		})
	}
	
	return c.JSON(fiber.Map{
		"status": "success",
		"data":   result,
	})
}

// DeleteStartup - DELETE /startup/:id - Hapus data startup
func DeleteStartup(c *fiber.Ctx) error {
	id := c.Params("id")
	collection := "startup"
	
	result, err := helper.DeleteDoc(collection, bson.M{"_id": id})
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"status":  "error",
			"message": "Gagal menghapus data startup: " + err.Error(),
		})
	}
	
	return c.JSON(fiber.Map{
		"status": "success",
		"data":   result,
	})
}

// CreatePendanaan - POST /startup/pendanaan - Catat pengajuan/pemberian dana hibah
func CreatePendanaan(c *fiber.Ctx) error {
	var req struct {
		StartupID    string  `json:"startup_id"`
		Diajukan     float64 `json:"diajukan"`
		Diterima     float64 `json:"diterima"`
		SumberDana   string  `json:"sumber_dana"`
		Status       string  `json:"status"`
	}
	
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"status":  "error",
			"message": "Invalid request body: " + err.Error(),
		})
	}
	
	// Validate required fields
	if req.StartupID == "" || req.Diajukan <= 0 {
		return c.Status(400).JSON(fiber.Map{
			"status":  "error",
			"message": "Startup ID dan jumlah dana yang diajukan wajib diisi",
		})
	}
	
	collection := "startup"
	
	pendanaan := model.Pendanaan{
		Diajukan:      req.Diajukan,
		Diterima:      req.Diterima,
		SumberDana:    req.SumberDana,
		TanggalPengajuan: time.Now(),
		Status:        req.Status,
	}
	
	if req.Status == "Disetujui" && req.Diterima > 0 {
		pendanaan.TanggalPenerimaan = time.Now()
	}
	
	update := bson.M{
		"$set": bson.M{
			"pendanaan":  pendanaan,
			"updated_at": time.Now(),
		},
	}
	
	result, err := helper.UpdateDoc(collection, bson.M{"_id": req.StartupID}, update)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"status":  "error",
			"message": "Gagal mencatat pendanaan: " + err.Error(),
		})
	}
	
	return c.JSON(fiber.Map{
		"status": "success",
		"data":   result,
	})
}

// GetMentoringLog - GET /startup/mentoring/:id - Ambil logbook bimbingan
func GetMentoringLog(c *fiber.Ctx) error {
	id := c.Params("id")
	collection := "startup"
	
	data, err := helper.GetOneDoc(collection, bson.M{"_id": id})
	if err != nil {
		return c.Status(404).JSON(fiber.Map{
			"status":  "error",
			"message": "Data startup tidak ditemukan untuk ID: " + id,
		})
	}
	
	// Extract mentoring log from the data
	// The data is returned as interface{}, so we need to handle it appropriately
	// For simplicity, we return the full data and let the frontend filter
	
	return c.JSON(fiber.Map{
		"status": "success",
		"data":   data,
	})
}
