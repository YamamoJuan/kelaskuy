package services

import (
	"errors"
	"fmt"
	"strings"

	"smart-class-schedule-analyzer/internal/models"
	"smart-class-schedule-analyzer/internal/repositories"
)

// ScheduleService mengelola seluruh logika bisnis aplikasi
type ScheduleService struct {
	Repo *repositories.ScheduleRepository
}

// NewScheduleService adalah constructor untuk ScheduleService
func NewScheduleService(repo *repositories.ScheduleRepository) *ScheduleService {
	return &ScheduleService{Repo: repo}
}

// ─────────────────────────────────────────────────────────────────
// BAGIAN 1: CRUD
// ─────────────────────────────────────────────────────────────────

// AddSchedule menambahkan jadwal baru dengan validasi dasar
func (s *ScheduleService) AddSchedule(schedule *models.Schedule) error {
	if schedule.CourseName == "" || schedule.Day == "" ||
		schedule.StartTime == "" || schedule.EndTime == "" {
		return errors.New("course_name, day, start_time, dan end_time wajib diisi")
	}

	if schedule.StartTime >= schedule.EndTime {
		return errors.New("start_time harus lebih awal dari end_time")
	}

	return s.Repo.Create(schedule)
}

// GetAllSchedules mengambil semua jadwal
func (s *ScheduleService) GetAllSchedules() ([]models.Schedule, error) {
	return s.Repo.FindAll()
}

// UpdateSchedule memperbarui jadwal berdasarkan ID
func (s *ScheduleService) UpdateSchedule(id uint, updated *models.Schedule) error {
	existing, err := s.Repo.FindByID(id)
	if err != nil {
		return errors.New("jadwal dengan ID tersebut tidak ditemukan")
	}

	if updated.CourseName == "" || updated.Day == "" ||
		updated.StartTime == "" || updated.EndTime == "" {
		return errors.New("course_name, day, start_time, dan end_time wajib diisi")
	}

	if updated.StartTime >= updated.EndTime {
		return errors.New("start_time harus lebih awal dari end_time")
	}

	updated.ID = existing.ID

	return s.Repo.Update(updated)
}

// DeleteSchedule menghapus jadwal berdasarkan ID
func (s *ScheduleService) DeleteSchedule(id uint) error {
	if _, err := s.Repo.FindByID(id); err != nil {
		return errors.New("jadwal dengan ID tersebut tidak ditemukan")
	}

	return s.Repo.Delete(id)
}

// ─────────────────────────────────────────────────────────────────
// BAGIAN 2: SEARCHING — Sequential Search O(n)
// ─────────────────────────────────────────────────────────────────

// SearchByCourseName melakukan pencarian sekuensial berdasarkan nama mata kuliah
func (s *ScheduleService) SearchByCourseName(keyword string) ([]models.Schedule, error) {
	all, err := s.Repo.FindAll()
	if err != nil {
		return nil, err
	}

	keyword = strings.ToLower(keyword)
	var result []models.Schedule

	for i := 0; i < len(all); i++ {
		if strings.Contains(strings.ToLower(all[i].CourseName), keyword) {
			result = append(result, all[i])
		}
	}

	return result, nil
}

// ─────────────────────────────────────────────────────────────────
// BAGIAN 3: SORTING — Bubble Sort berdasarkan Hari & Jam
// ─────────────────────────────────────────────────────────────────

// GetSortedSchedules mengurutkan jadwal dengan Bubble Sort
func (s *ScheduleService) GetSortedSchedules() ([]models.Schedule, error) {
	schedules, err := s.Repo.FindAll()
	if err != nil {
		return nil, err
	}

	n := len(schedules)

	for i := 0; i < n-1; i++ {
		for j := 0; j < n-i-1; j++ {
			dayJ := dayOrder(schedules[j].Day)
			dayJ1 := dayOrder(schedules[j+1].Day)

			shouldSwap := dayJ > dayJ1 ||
				(dayJ == dayJ1 && schedules[j].StartTime > schedules[j+1].StartTime)

			if shouldSwap {
				schedules[j], schedules[j+1] = schedules[j+1], schedules[j]
			}
		}
	}

	return schedules, nil
}

// dayOrder mengembalikan angka urutan hari
func dayOrder(day string) int {
	order := map[string]int{
		"Senin":  1,
		"Selasa": 2,
		"Rabu":   3,
		"Kamis":  4,
		"Jumat":  5,
		"Sabtu":  6,
		"Minggu": 7,
	}

	if val, ok := order[day]; ok {
		return val
	}

	return 8
}

// ─────────────────────────────────────────────────────────────────
// BAGIAN 4: CONFLICT DETECTION — Deteksi Jadwal Bentrok
// ─────────────────────────────────────────────────────────────────

// DetectConflicts mendeteksi semua pasangan jadwal yang bertabrakan
func (s *ScheduleService) DetectConflicts() ([]models.ConflictPair, error) {
	schedules, err := s.Repo.FindAll()
	if err != nil {
		return nil, err
	}

	var conflicts []models.ConflictPair

	for i := 0; i < len(schedules); i++ {
		for j := i + 1; j < len(schedules); j++ {
			if isTimeConflict(schedules[i], schedules[j]) {
				conflicts = append(conflicts, models.ConflictPair{
					Schedule1: schedules[i],
					Schedule2: schedules[j],
					Message: fmt.Sprintf(
						"⚠️ Bentrok: '%s' dan '%s' di hari %s (%s-%s vs %s-%s)",
						schedules[i].CourseName,
						schedules[j].CourseName,
						schedules[i].Day,
						schedules[i].StartTime,
						schedules[i].EndTime,
						schedules[j].StartTime,
						schedules[j].EndTime,
					),
				})
			}
		}
	}

	return conflicts, nil
}

// isTimeConflict memeriksa apakah dua jadwal saling bertabrakan
func isTimeConflict(a, b models.Schedule) bool {
	if a.Day != b.Day {
		return false
	}

	return a.StartTime < b.EndTime && b.StartTime < a.EndTime
}

// ─────────────────────────────────────────────────────────────────
// BAGIAN 5: PENCARIAN NILAI EKSTREM — Min & Max Durasi
// ─────────────────────────────────────────────────────────────────

// calculateDuration menghitung durasi kelas dalam menit dari format HH:MM
func calculateDuration(start, end string) int {
	var sh, sm, eh, em int

	fmt.Sscanf(start, "%d:%d", &sh, &sm)
	fmt.Sscanf(end, "%d:%d", &eh, &em)

	return (eh*60 + em) - (sh*60 + sm)
}

// FindLongestCourse mencari mata kuliah dengan durasi terlama
func (s *ScheduleService) FindLongestCourse() (*models.Schedule, error) {
	schedules, err := s.Repo.FindAll()
	if err != nil {
		return nil, err
	}

	if len(schedules) == 0 {
		return nil, errors.New("tidak ada data jadwal")
	}

	maxIdx := 0

	for i := 1; i < len(schedules); i++ {
		currentDuration := calculateDuration(schedules[i].StartTime, schedules[i].EndTime)
		maxDuration := calculateDuration(schedules[maxIdx].StartTime, schedules[maxIdx].EndTime)

		if currentDuration > maxDuration {
			maxIdx = i
		}
	}

	return &schedules[maxIdx], nil
}

// FindShortestCourse mencari mata kuliah dengan durasi tersingkat
func (s *ScheduleService) FindShortestCourse() (*models.Schedule, error) {
	schedules, err := s.Repo.FindAll()
	if err != nil {
		return nil, err
	}

	if len(schedules) == 0 {
		return nil, errors.New("tidak ada data jadwal")
	}

	minIdx := 0

	for i := 1; i < len(schedules); i++ {
		currentDuration := calculateDuration(schedules[i].StartTime, schedules[i].EndTime)
		minDuration := calculateDuration(schedules[minIdx].StartTime, schedules[minIdx].EndTime)

		if currentDuration < minDuration {
			minIdx = i
		}
	}

	return &schedules[minIdx], nil
}

// ─────────────────────────────────────────────────────────────────
// BAGIAN 6: REKURSIF — Total Durasi Semua Jadwal
// ─────────────────────────────────────────────────────────────────

// calcTotalDurationRecursive menghitung total durasi semua jadwal secara rekursif
func calcTotalDurationRecursive(schedules []models.Schedule) int {
	if len(schedules) == 0 {
		return 0
	}

	first := calculateDuration(schedules[0].StartTime, schedules[0].EndTime)

	return first + calcTotalDurationRecursive(schedules[1:])
}

// ─────────────────────────────────────────────────────────────────
// BAGIAN 7: ANALISIS JADWAL — Ringkasan Lengkap
// ─────────────────────────────────────────────────────────────────

// GetAnalysis menghasilkan ringkasan analisis jadwal secara menyeluruh
func (s *ScheduleService) GetAnalysis() (*models.AnalysisResult, error) {
	schedules, err := s.Repo.FindAll()
	if err != nil {
		return nil, err
	}

	if len(schedules) == 0 {
		return &models.AnalysisResult{
			TotalSchedules:  0,
			TotalCredits:    0,
			TotalDuration:   0,
			BusiestDay:      "-",
			EmptiestDay:     "-",
			LongestCourse:   nil,
			ShortestCourse:  nil,
			SchedulesPerDay: map[string]int{},
		}, nil
	}

	schedulesPerDay := make(map[string]int)
	totalCredits := 0

	for _, sc := range schedules {
		schedulesPerDay[sc.Day]++
		totalCredits += sc.Credit
	}

	busiestDay, emptiestDay := findBusiestAndEmptiest(schedulesPerDay)

	totalDuration := calcTotalDurationRecursive(schedules)

	longestCourse, _ := s.FindLongestCourse()
	shortestCourse, _ := s.FindShortestCourse()

	return &models.AnalysisResult{
		TotalSchedules:  len(schedules),
		TotalCredits:    totalCredits,
		TotalDuration:   totalDuration,
		BusiestDay:      busiestDay,
		EmptiestDay:     emptiestDay,
		LongestCourse:   longestCourse,
		ShortestCourse:  shortestCourse,
		SchedulesPerDay: schedulesPerDay,
	}, nil
}

// findBusiestAndEmptiest mencari hari paling padat dan paling kosong.
// Hari yang tidak punya jadwal dihitung 0.
func findBusiestAndEmptiest(schedulesPerDay map[string]int) (string, string) {
	days := []string{
		"Senin",
		"Selasa",
		"Rabu",
		"Kamis",
		"Jumat",
		"Sabtu",
		"Minggu",
	}

	maxCount := -1
	minCount := int(^uint(0) >> 1)

	busiestDay := "-"
	emptiestDay := "-"

	for _, day := range days {
		count := schedulesPerDay[day]

		if count > maxCount {
			maxCount = count
			busiestDay = day
		}

		if count < minCount {
			minCount = count
			emptiestDay = day
		}
	}

	return busiestDay, emptiestDay
}