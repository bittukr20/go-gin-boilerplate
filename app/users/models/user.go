package models

import "github.com/google/uuid"

// User maps to the "user" table. phone_number is jsonb.
type User struct {
	ID          uuid.UUID `gorm:"column:id;type:uuid;primary_key;default:uuid_generate_v4()"`
	FullName    string    `gorm:"column:full_name"`
	PhoneNumber string    `gorm:"column:phone_number;type:jsonb"`
}

func (User) TableName() string { return "user" }
