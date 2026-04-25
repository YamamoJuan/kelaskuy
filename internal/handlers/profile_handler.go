package handlers

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"smart-class-schedule-analyzer/internal/models"
	"smart-class-schedule-analyzer/internal/services"

	"github.com/gin-gonic/gin"
)

type ProfileHandler struct {
	Service *services.ProfileService
}

func NewProfileHandler(service *services.ProfileService) *ProfileHandler {
	return &ProfileHandler{Service: service}
}

func (h *ProfileHandler) GetProfile(c *gin.Context) {
	profile, err := h.Service.GetProfile()
	if err != nil {
		respond(c, http.StatusOK, true, "Profile belum diisi", nil)
		return
	}
	respond(c, http.StatusOK, true, "Profile berhasil diambil", profile)
}

func (h *ProfileHandler) SaveProfile(c *gin.Context) {
	var req models.StudentProfile
	if err := c.ShouldBindJSON(&req); err != nil {
		respond(c, http.StatusBadRequest, false, "Format JSON tidak valid", nil)
		return
	}
	if err := h.Service.SaveProfile(&req); err != nil {
		respond(c, http.StatusBadRequest, false, err.Error(), nil)
		return
	}
	respond(c, http.StatusOK, true, "Profile berhasil disimpan", req)
}

func (h *ProfileHandler) UploadPhoto(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 2<<20)

	file, err := c.FormFile("photo")
	if err != nil {
		respond(c, http.StatusBadRequest, false, "Gagal upload file atau ukuran melebihi 2MB", nil)
		return
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))
	if ext != ".jpg" && ext != ".jpeg" && ext != ".png" && ext != ".webp" {
		respond(c, http.StatusBadRequest, false, "Format file harus jpg, jpeg, png, atau webp", nil)
		return
	}

	uploadDir := "./uploads/profile"
	if err := os.MkdirAll(uploadDir, os.ModePerm); err != nil {
		respond(c, http.StatusInternalServerError, false, "Gagal membuat folder upload", nil)
		return
	}

	newFileName := fmt.Sprintf("avatar_%d%s", time.Now().Unix(), ext)
	savePath := filepath.Join(uploadDir, newFileName)

	if err := c.SaveUploadedFile(file, savePath); err != nil {
		respond(c, http.StatusInternalServerError, false, "Gagal menyimpan file", nil)
		return
	}

	profilePath := "/uploads/profile/" + newFileName

	existing, _ := h.Service.GetProfile()
	if existing == nil {
		existing = &models.StudentProfile{
			FullName:       "Mahasiswa Baru",
			NIM:            "-",
			ClassName:      "-",
			Major:          "-",
			EnrollmentYear: time.Now().Year(),
		}
	}
	existing.ProfilePhoto = profilePath
	h.Service.SaveProfile(existing)

	respond(c, http.StatusOK, true, "Foto profile berhasil diupload", gin.H{"path": profilePath})
}

func (h *ProfileHandler) DeletePhoto(c *gin.Context) {
	if err := h.Service.DeletePhoto(); err != nil {
		respond(c, http.StatusBadRequest, false, err.Error(), nil)
		return
	}
	respond(c, http.StatusOK, true, "Foto berhasil dihapus", nil)
}