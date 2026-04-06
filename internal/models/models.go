package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	Name         string         `gorm:"not null" json:"name"`
	Phone        string         `gorm:"unique;not null" json:"phone"`
	Email        string         `json:"email"`
	Address      string         `json:"address"`
	Status       string         `gorm:"default:'Pending'" json:"status"` // Pending, Active
	Role         string         `gorm:"default:'Customer'" json:"role"`   // Customer, Admin
	PasswordHash string         `gorm:"not null" json:"-"`
	CreatedAt    time.Time      `json:"createdAt"`
	UpdatedAt    time.Time      `json:"updatedAt"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

type Grain struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	Type        string         `gorm:"unique;not null" json:"type"`
	CurrentRate float64        `gorm:"not null" json:"currentRate"`
	CreatedAt   time.Time      `json:"createdAt"`
	UpdatedAt   time.Time      `json:"updatedAt"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

type Transaction struct {
	ID            uint           `gorm:"primaryKey" json:"id"`
	UserID        uint           `gorm:"not null" json:"userId"`
	User          User           `gorm:"foreignKey:UserID" json:"user"`
	GrainID       uint           `gorm:"not null" json:"grainId"`
	Grain         Grain          `gorm:"foreignKey:GrainID" json:"grain"`
	Weight        float64        `gorm:"not null" json:"weight"`
	TotalPrice    float64        `gorm:"not null" json:"totalPrice"`
	Date          time.Time      `json:"date"`
	PaymentStatus string         `gorm:"default:'Unpaid'" json:"paymentStatus"` // Paid, Unpaid
	PaymentWay    string         `gorm:"default:''" json:"paymentWay"`          // Cash, Online
	CreatedAt     time.Time      `json:"createdAt"`
	UpdatedAt     time.Time      `json:"updatedAt"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
}

type Settings struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	OwnerUPIID      string    `json:"ownerUpiId"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}
