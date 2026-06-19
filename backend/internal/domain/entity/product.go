package entity

import "time"

type Product struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	Name       string    `json:"name" gorm:"size:150;not null"`
	SKU        string    `json:"sku" gorm:"size:50;not null;uniqueIndex"`
	CategoryID uint      `json:"category_id" gorm:"not null"`
	SupplierID uint      `json:"supplier_id" gorm:"not null"`
	Price      float64   `json:"price" gorm:"type:decimal(12,2);not null;default:0"`
	Stock      int       `json:"stock" gorm:"not null;default:0"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
	Category   *Category `json:"category,omitempty" gorm:"foreignKey:CategoryID"`
	Supplier   *Supplier `json:"supplier,omitempty" gorm:"foreignKey:SupplierID"`
}

func (Product) TableName() string { return "products" }
