package model

import (
	"time"
	"gorm.io/gorm"
)

type Client struct {
	gorm.Model
	Name        string    `json:"name" gorm:"not null"` 
	Email       string    `json:"email" gorm:"unique;not null"` 
	DateOfBirth time.Time `json:"date_of_birth" gorm:"not null"` 
}