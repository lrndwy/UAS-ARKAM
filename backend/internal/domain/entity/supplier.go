package entity

import "time"

type Supplier struct {
	ID           uint      `json:"id" gorm:"primaryKey"`
	Name         string    `json:"name" gorm:"size:150;not null"`
	ContactEmail string    `json:"contact_email" gorm:"size:150"`
	Phone        string    `json:"phone" gorm:"size:30"`
	Address      string    `json:"address" gorm:"type:text"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (Supplier) TableName() string { return "suppliers" }
