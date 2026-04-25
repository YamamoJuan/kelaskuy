package models

// Schedule adalah tipe bentukan (struct) utama yang merepresentasikan jadwal kuliah
type Schedule struct {
	ID         uint   `json:"id"          gorm:"primaryKey;autoIncrement"`
	CourseName string `json:"course_name" gorm:"not null"`
	Lecturer   string `json:"lecturer"`
	Day        string `json:"day"         gorm:"not null"`
	StartTime  string `json:"start_time"  gorm:"not null"` // format: "08:00"
	EndTime    string `json:"end_time"    gorm:"not null"` // format: "10:00"
	Room       string `json:"room"`
	Credit     int    `json:"credit"` // SKS
}

// AnalysisResult menyimpan hasil ringkasan analisis jadwal
type AnalysisResult struct {
	TotalSchedules  int            `json:"total_schedules"`
	TotalCredits    int            `json:"total_credits"`
	TotalDuration   int            `json:"total_duration_minutes"`
	BusiestDay      string         `json:"busiest_day"`
	EmptiestDay     string         `json:"emptiest_day"`
	LongestCourse   *Schedule      `json:"longest_course"`
	ShortestCourse  *Schedule      `json:"shortest_course"`
	SchedulesPerDay map[string]int `json:"schedules_per_day"`
}

// ConflictPair menyimpan pasangan jadwal yang bentrok
type ConflictPair struct {
	Schedule1 Schedule `json:"schedule_1"`
	Schedule2 Schedule `json:"schedule_2"`
	Message   string   `json:"message"`
}