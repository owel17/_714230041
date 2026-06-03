package controller

import (
	"portal-informasi-akademik/helper"
	"portal-informasi-akademik/model"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// GetAllYudisium - GET /yudisium - Ambil semua pengajuan yudisium
func GetAllYudisium(c *fiber.Ctx) error {
	collection := "yudisium"
	
	data, err := helper.GetAllDoc(collection, bson.M{})
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"status":  "error",
			"message": "Gagal mengambil data yudisium: " + err.Error(),
		})
	}
	
	return c.JSON(fiber.Map{
		"status": "success",
		"data":   data,
	})
}

// GetYudisiumByNPM - GET /yudisium/:npm - Ambil status yudisium mahasiswa tertentu
func GetYudisiumByNPM(c *fiber.Ctx) error {
	npm := c.Params("npm")
	collection := "yudisium"
	
	data, err := helper.GetOneDoc(collection, bson.M{"npm": npm})
	if err != nil {
		return c.Status(404).JSON(fiber.Map{
			"status":  "error",
			"message": "Data yudisium tidak ditemukan untuk NPM: " + npm,
		})
	}
	
	return c.JSON(fiber.Map{
		"status": "success",
		"data":   data,
	})
}

// CreateYudisium - POST /yudisium - Tambah pendaftaran yudisium baru
func CreateYudisium(c *fiber.Ctx) error {
	var yudisium model.Yudisium
	
	if err := c.BodyParser(&yudisium); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"status":  "error",
			"message": "Invalid request body: " + err.Error(),
		})
	}
	
	// Set default values
	yudisium.Status = "Pending"
	yudisium.CreatedAt = time.Now()
	yudisium.UpdatedAt = time.Now()
	
	// Validate required fields
	if yudisium.NPM == "" || yudisium.Nama == "" {
		return c.Status(400).JSON(fiber.Map{
			"status":  "error",
			"message": "NPM dan Nama wajib diisi",
		})
	}
	
	collection := "yudisium"
	
	result, err := helper.InsertOneDoc(collection, yudisium)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"status":  "error",
			"message": "Gagal membuat pendaftaran yudisium: " + err.Error(),
		})
	}
	
	return c.Status(201).JSON(fiber.Map{
		"status": "success",
		"data":   result,
	})
}

// UpdateYudisium - PUT /yudisium/:id - Update status verifikasi
func UpdateYudisium(c *fiber.Ctx) error {
	id := c.Params("id")
	
	var updateData struct {
		Status   string  `json:"status"`
		Predikat string  `json:"predikat"`
		IPK      float64 `json:"ipk"`
	}
	
	if err := c.BodyParser(&updateData); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"status":  "error",
			"message": "Invalid request body: " + err.Error(),
		})
	}
	
	// Validate status
	if updateData.Status != "Disetujui" && updateData.Status != "Ditolak" && updateData.Status != "Pending" {
		return c.Status(400).JSON(fiber.Map{
			"status":  "error",
			"message": "Status harus berupa: Pending, Disetujui, atau Ditolak",
		})
	}
	
	collection := "yudisium"
	
	update := bson.M{
		"$set": bson.M{
			"status":     updateData.Status,
			"updated_at": time.Now(),
		},
	}
	
	// Only update predikat and IPK if provided
	if updateData.Predikat != "" {
		update["$set"].(bson.M)["predikat"] = updateData.Predikat
	}
	if updateData.IPK > 0 {
		update["$set"].(bson.M)["ipk"] = updateData.IPK
	}
	
	result, err := helper.UpdateDoc(collection, bson.M{"_id": id}, update)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"status":  "error",
			"message": "Gagal update data yudisium: " + err.Error(),
		})
	}
	
	return c.JSON(fiber.Map{
		"status": "success",
		"data":   result,
	})
}

// DeleteYudisium - DELETE /yudisium/:id - Batalkan pengajuan
func DeleteYudisium(c *fiber.Ctx) error {
	id := c.Params("id")
	collection := "yudisium"
	
	result, err := helper.DeleteDoc(collection, bson.M{"_id": id})
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"status":  "error",
			"message": "Gagal menghapus data yudisium: " + err.Error(),
		})
	}
	
	return c.JSON(fiber.Map{
		"status": "success",
		"data":   result,
	})
}

// GetWisudawan - GET /kelulusan/wisudawan - Daftar mahasiswa yang disetujui/lulus
func GetWisudawan(c *fiber.Ctx) error {
	collection := "yudisium"
	
	// Filter for approved students only
	filter := bson.M{"status": "Disetujui"}
	
	// Sort by created_at descending
	opts := options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}})
	
	data, err := helper.GetAllDoc(collection, filter)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"status":  "error",
			"message": "Gagal mengambil data wisudawan: " + err.Error(),
		})
	}
	
	return c.JSON(fiber.Map{
		"status": "success",
		"data":   data,
	})
}
