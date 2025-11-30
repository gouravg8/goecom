package models

import "time"

type User struct {
	Id        int       `json:"id" gorm:"primary_key"`
	Name      string    `json:"name"`
	Email     string    `json:"email" gorm:"unique_index"`
	Password  string    `json:"-"`
	CreatedAt time.Time `json:"created_at"`
}
