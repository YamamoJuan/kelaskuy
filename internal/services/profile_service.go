package services

import (
	"errors"
	"smart-class-schedule-analyzer/internal/models"
	"smart-class-schedule-analyzer/internal/repositories"
)

type ProfileService struct {
	Repo *repositories.ProfileRepository
}

func NewProfileService(repo *repositories.ProfileRepository) *ProfileService {
	return &ProfileService{Repo: repo}
}

func (s *ProfileService) GetProfile() (*models.StudentProfile, error) {
	return s.Repo.GetProfile()
}

func (s *ProfileService) SaveProfile(req *models.StudentProfile) error {
	// Validasi Bisnis
	if req.FullName == "" || req.NIM == "" || req.ClassName == "" || req.Major == "" || req.EnrollmentYear == 0 {
		return errors.New("semua field profil (kecuali foto) wajib diisi")
	}
	if req.EnrollmentYear < 2000 || req.EnrollmentYear > 2100 {
		return errors.New("tahun angkatan tidak valid")
	}

	return s.Repo.SaveProfile(req)
}

func (s *ProfileService) DeletePhoto() error {
	profile, err := s.Repo.GetProfile()
	if err != nil {
		return errors.New("profil belum diisi")
	}
	
	// Set foto menjadi kosong
	profile.ProfilePhoto = ""
	return s.Repo.SaveProfile(profile)
}