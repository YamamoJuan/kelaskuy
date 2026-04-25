package repositories

import (
	"smart-class-schedule-analyzer/internal/models"

	"gorm.io/gorm"
)

type ProfileRepository struct {
	DB *gorm.DB
}

func NewProfileRepository(db *gorm.DB) *ProfileRepository {
	return &ProfileRepository{DB: db}
}

// GetProfile mengambil data profile pertama.
// Aplikasi ini diasumsikan hanya untuk 1 user.
func (r *ProfileRepository) GetProfile() (*models.StudentProfile, error) {
	var profile models.StudentProfile

	if err := r.DB.First(&profile).Error; err != nil {
		return nil, err
	}

	return &profile, nil
}

// SaveProfile melakukan insert atau update profile.
// Jika data profile dikirim dari form tanpa foto, foto lama tetap dipertahankan.
// Jika DeletePhoto mengirim ProfilePhoto kosong dari data profile yang sudah punya ID,
// maka foto benar-benar dikosongkan.
func (r *ProfileRepository) SaveProfile(profile *models.StudentProfile) error {
	var existing models.StudentProfile

	err := r.DB.First(&existing).Error

	if err == gorm.ErrRecordNotFound {
		return r.DB.Create(profile).Error
	}

	if err != nil {
		return err
	}

	incomingID := profile.ID

	profile.ID = existing.ID

	if incomingID == 0 && profile.ProfilePhoto == "" {
		profile.ProfilePhoto = existing.ProfilePhoto
	}

	return r.DB.Save(profile).Error
}