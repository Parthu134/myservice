package models

import "time"

type User struct {
	ID int64 `json:"id" gorm:"primarykey; autoincrement"`
	Name string `json:"name" gorm:"size:255;not null; uniqueIndex"`
	Email string `json:"email" gorm:"size:255;not null"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
