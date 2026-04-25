package repositories

import (
	"smart-class-schedule-analyzer/internal/models"

	"gorm.io/gorm"
)

// ScheduleRepository menangani semua operasi database (CRUD)
type ScheduleRepository struct {
	DB *gorm.DB
}

// NewScheduleRepository adalah constructor untuk ScheduleRepository
func NewScheduleRepository(db *gorm.DB) *ScheduleRepository {
	return &ScheduleRepository{DB: db}
}

// Create menyimpan jadwal baru ke database
func (r *ScheduleRepository) Create(schedule *models.Schedule) error {
	return r.DB.Create(schedule).Error
}

// FindAll mengambil seluruh jadwal dari database
func (r *ScheduleRepository) FindAll() ([]models.Schedule, error) {
	var schedules []models.Schedule
	err := r.DB.Find(&schedules).Error
	return schedules, err
}

// FindByID mencari satu jadwal berdasarkan ID
func (r *ScheduleRepository) FindByID(id uint) (*models.Schedule, error) {
	var schedule models.Schedule
	if err := r.DB.First(&schedule, id).Error; err != nil {
		return nil, err
	}
	return &schedule, nil
}

// Update memperbarui data jadwal yang sudah ada
func (r *ScheduleRepository) Update(schedule *models.Schedule) error {
	return r.DB.Save(schedule).Error
}

// Delete menghapus jadwal berdasarkan ID
func (r *ScheduleRepository) Delete(id uint) error {
	return r.DB.Delete(&models.Schedule{}, id).Error
}