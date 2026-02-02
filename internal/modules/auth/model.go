package auth

import "time"

type User struct {
	ID        uint   `gorm:"primaryKey"`
	Email     string `gorm:"uniqueIndex;not null"`
	Password  string
	CreatedAt time.Time
	UpatedAt  time.Time
}
