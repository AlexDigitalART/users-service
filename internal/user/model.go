package user

import "gorm.io/gorm"

type User struct {
	gorm.Model
	ID    uint32 `gorm:"primaryKey;autoIncrement"`
	Email string `gorm:"uniqueIndex;not null"`
	Name  string
}
