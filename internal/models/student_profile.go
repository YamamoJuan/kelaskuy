package models

import "time"

type StudentProfile struct {
	ID             uint      `json:"id" gorm:"primaryKey;autoIncrement"`
	FullName       string    `json:"full_name" gorm:"not null"`
	NIM            string    `json:"nim" gorm:"not null;unique"`
	ClassName      string    `json:"class_name" gorm:"not null"`
	Major          string    `json:"major" gorm:"not null"`
	EnrollmentYear int       `json:"enrollment_year" gorm:"not null"`
	ProfilePhoto   string    `json:"profile_photo"` // path file seperti "/uploads/profile/img.jpg"
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}