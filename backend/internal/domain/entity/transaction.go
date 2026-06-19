package entity

import "time"

type TransactionType string

const (
	TransactionIn  TransactionType = "IN"
	TransactionOut TransactionType = "OUT"
)

type Transaction struct {
	ID        uint            `json:"id" gorm:"primaryKey"`
	ProductID uint            `json:"product_id" gorm:"not null"`
	Qty       int             `json:"qty" gorm:"not null"`
	Type      TransactionType `json:"type" gorm:"type:enum('IN','OUT');not null"`
	Notes     string          `json:"notes" gorm:"type:text"`
	CreatedAt time.Time       `json:"created_at"`
	Product   *Product        `json:"product,omitempty" gorm:"foreignKey:ProductID"`
}

func (Transaction) TableName() string { return "transactions" }
