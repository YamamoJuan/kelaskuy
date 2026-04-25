package handlers

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"smart-class-schedule-analyzer/internal/models"
	"smart-class-schedule-analyzer/internal/services"

	"github.com/gin-gonic/gin"
)

type ImportHandler struct {
	Service *services.ImportService
}

type SaveKSMImportRequest struct {
	Schedules []models.Schedule `json:"schedules"`
}

func NewImportHandler(service *services.ImportService) *ImportHandler {
	return &ImportHandler{Service: service}
}

// PreviewKSM menangani upload PDF KSM dan mengembalikan hasil parsing sebagai JSON.
func (h *ImportHandler) PreviewKSM(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 10<<20) // 10 MB

	file, err := c.FormFile("file")
	if err != nil {
		respond(c, http.StatusBadRequest, false, "File KSM wajib diupload dengan field name 'file'", nil)
		return
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))
	if ext != ".pdf" {
		respond(c, http.StatusBadRequest, false, "File KSM harus berformat PDF", nil)
		return
	}

	tempFile, err := os.CreateTemp("", "ksm-*.pdf")
	if err != nil {
		respond(c, http.StatusInternalServerError, false, "Gagal membuat file sementara", nil)
		return
	}
	tempPath := tempFile.Name()
	tempFile.Close()
	defer os.Remove(tempPath)

	if err := c.SaveUploadedFile(file, tempPath); err != nil {
		respond(c, http.StatusInternalServerError, false, "Gagal menyimpan file sementara", nil)
		return
	}

	schedules, err := h.Service.PreviewKSM(tempPath)
	if err != nil {
		respond(c, http.StatusBadRequest, false, "Gagal menganalisis KSM: "+err.Error(), nil)
		return
	}

	respond(c, http.StatusOK, true, "KSM berhasil dianalisis", schedules)
}

// SaveKSM menyimpan jadwal hasil preview import KSM ke database.
func (h *ImportHandler) SaveKSM(c *gin.Context) {
	var req SaveKSMImportRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		respond(c, http.StatusBadRequest, false, "Format JSON tidak valid", nil)
		return
	}

	if len(req.Schedules) == 0 {
		respond(c, http.StatusBadRequest, false, "Tidak ada jadwal untuk disimpan", nil)
		return
	}

	if err := h.Service.SaveImportedSchedules(req.Schedules); err != nil {
		respond(c, http.StatusBadRequest, false, err.Error(), nil)
		return
	}

	respond(c, http.StatusCreated, true, "Jadwal dari KSM berhasil disimpan", nil)
}