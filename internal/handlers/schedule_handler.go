package handlers

import (
	"net/http"
	"strconv"

	"smart-class-schedule-analyzer/internal/models"
	"smart-class-schedule-analyzer/internal/services"

	"github.com/gin-gonic/gin"
)

// ScheduleHandler menjembatani HTTP request dengan service layer
type ScheduleHandler struct {
	Service *services.ScheduleService
}

// NewScheduleHandler adalah constructor untuk ScheduleHandler
func NewScheduleHandler(service *services.ScheduleService) *ScheduleHandler {
	return &ScheduleHandler{Service: service}
}

// respond adalah prosedur pembantu untuk response sukses yang konsisten (PROSEDUR)
func respond(c *gin.Context, code int, success bool, message string, data interface{}) {
	c.JSON(code, gin.H{
		"success": success,
		"message": message,
		"data":    data,
	})
}

// GetAllSchedules menangani GET /api/schedules
func (h *ScheduleHandler) GetAllSchedules(c *gin.Context) {
	schedules, err := h.Service.GetAllSchedules()
	if err != nil {
		respond(c, http.StatusInternalServerError, false, "Gagal mengambil jadwal", nil)
		return
	}
	respond(c, http.StatusOK, true, "Berhasil mengambil semua jadwal", schedules)
}

// CreateSchedule menangani POST /api/schedules
func (h *ScheduleHandler) CreateSchedule(c *gin.Context) {
	var schedule models.Schedule
	if err := c.ShouldBindJSON(&schedule); err != nil {
		respond(c, http.StatusBadRequest, false, "Format JSON tidak valid: "+err.Error(), nil)
		return
	}
	if err := h.Service.AddSchedule(&schedule); err != nil {
		respond(c, http.StatusBadRequest, false, err.Error(), nil)
		return
	}
	respond(c, http.StatusCreated, true, "Jadwal berhasil ditambahkan", schedule)
}

// UpdateSchedule menangani PUT /api/schedules/:id
func (h *ScheduleHandler) UpdateSchedule(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		respond(c, http.StatusBadRequest, false, "ID tidak valid", nil)
		return
	}

	var updated models.Schedule
	if err := c.ShouldBindJSON(&updated); err != nil {
		respond(c, http.StatusBadRequest, false, "Format JSON tidak valid", nil)
		return
	}

	if err := h.Service.UpdateSchedule(uint(id), &updated); err != nil {
		respond(c, http.StatusNotFound, false, err.Error(), nil)
		return
	}
	respond(c, http.StatusOK, true, "Jadwal berhasil diperbarui", updated)
}

// DeleteSchedule menangani DELETE /api/schedules/:id
func (h *ScheduleHandler) DeleteSchedule(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		respond(c, http.StatusBadRequest, false, "ID tidak valid", nil)
		return
	}

	if err := h.Service.DeleteSchedule(uint(id)); err != nil {
		respond(c, http.StatusNotFound, false, err.Error(), nil)
		return
	}
	respond(c, http.StatusOK, true, "Jadwal berhasil dihapus", nil)
}

// SearchSchedules menangani GET /api/schedules/search?keyword=
func (h *ScheduleHandler) SearchSchedules(c *gin.Context) {
	keyword := c.Query("keyword")
	if keyword == "" {
		respond(c, http.StatusBadRequest, false, "Parameter 'keyword' wajib diisi", nil)
		return
	}

	results, err := h.Service.SearchByCourseName(keyword)
	if err != nil {
		respond(c, http.StatusInternalServerError, false, "Gagal melakukan pencarian", nil)
		return
	}
	respond(c, http.StatusOK, true, "Hasil pencarian", results)
}

// GetConflicts menangani GET /api/schedules/conflicts
func (h *ScheduleHandler) GetConflicts(c *gin.Context) {
	conflicts, err := h.Service.DetectConflicts()
	if err != nil {
		respond(c, http.StatusInternalServerError, false, "Gagal mendeteksi bentrok", nil)
		return
	}
	respond(c, http.StatusOK, true, "Deteksi bentrok jadwal", conflicts)
}

// GetSortedSchedules menangani GET /api/schedules/sorted
func (h *ScheduleHandler) GetSortedSchedules(c *gin.Context) {
	schedules, err := h.Service.GetSortedSchedules()
	if err != nil {
		respond(c, http.StatusInternalServerError, false, "Gagal mengurutkan jadwal", nil)
		return
	}
	respond(c, http.StatusOK, true, "Jadwal terurut berdasarkan hari dan jam", schedules)
}

// GetAnalysis menangani GET /api/schedules/analysis
func (h *ScheduleHandler) GetAnalysis(c *gin.Context) {
	analysis, err := h.Service.GetAnalysis()
	if err != nil {
		respond(c, http.StatusInternalServerError, false, "Gagal melakukan analisis", nil)
		return
	}
	respond(c, http.StatusOK, true, "Ringkasan analisis jadwal", analysis)
}