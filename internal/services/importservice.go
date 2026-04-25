package services

import (
	"errors"
	"fmt"
	"os"

	"smart-class-schedule-analyzer/internal/models"
	"smart-class-schedule-analyzer/internal/utils"
)

type ImportService struct {
	ScheduleService *ScheduleService
}

func NewImportService(scheduleService *ScheduleService) *ImportService {
	return &ImportService{ScheduleService: scheduleService}
}

// PreviewKSM membaca PDF KSM, mengekstrak teks, lalu mengubahnya menjadi data jadwal.
func (s *ImportService) PreviewKSM(pdfPath string) ([]models.Schedule, error) {
	text, err := utils.ExtractPlainTextFromPDF(pdfPath)
	if err != nil {
		return nil, err
	}

	// Debug file supaya kalau parsing gagal, kita bisa cek teks asli hasil ekstraksi.
	_ = os.WriteFile("debug_ksm_extracted.txt", []byte(text), 0644)

	schedules, err := utils.ParseKSMTextToSchedules(text)
	if err != nil {
		return nil, fmt.Errorf("%w. Debug ekstraksi tersimpan di debug_ksm_extracted.txt", err)
	}

	return schedules, nil
}

// SaveImportedSchedules menyimpan semua jadwal hasil preview ke database.
func (s *ImportService) SaveImportedSchedules(schedules []models.Schedule) error {
	if len(schedules) == 0 {
		return errors.New("tidak ada jadwal yang bisa disimpan")
	}

	for i := range schedules {
		schedules[i].ID = 0

		if schedules[i].Lecturer == "" {
			schedules[i].Lecturer = "-"
		}

		if err := s.ScheduleService.AddSchedule(&schedules[i]); err != nil {
			return err
		}
	}

	return nil
}