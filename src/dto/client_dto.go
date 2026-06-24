package dto

import (
	"time"
)

type CreateClientDTO struct {
	Name        string    `json:"name" gorm:"not null"` 
	Email       string    `json:"email" gorm:"unique;not null"` 
	DateOfBirth time.Time `json:"date_of_birth" gorm:"not null"` 
}

type UpdateClientDTO struct {
	Name        string    `json:"name" gorm:"not null"` 
	Email       string    `json:"email" gorm:"unique;not null"` 
	DateOfBirth time.Time `json:"date_of_birth" gorm:"not null"` 
}