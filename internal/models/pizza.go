package models

import (
	"time"

	"gorm.io/gorm"
)

type Pizza struct {
	UUID      string   `gorm:"type:char(36);primaryKey" json:"uuid"`
	Name      string   `gorm:"size:100;not null" json:"name"`
	Price     float64  `gorm:"type:decimal(10,2)" json:"price"`
	Reviews   []Review `gorm:"foreignKey:PizzaID" json:"reviews"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}
