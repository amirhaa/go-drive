package model

import "gorm.io/gorm"

type Token struct {
	gorm.Model
	UserID int
	Token  string `gorm:"varchar(255),not null"`
}
