package model

import (
	uuid "github.com/satori/go.uuid"
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Uuid     uuid.UUID `gorm:"type:uuid;index" json:"uuid"`
	Username string    `gorm:"varchar(60);not null;unique" json:"username"`
	Password string    `gorm:"varchar(255);not null" json:"_"`
}
