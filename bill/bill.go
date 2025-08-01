package bill

import (
	"time"
)

type Currency string

const (
	CurrencyUSD Currency = "USD"
	CurrencyGEL Currency = "GEL"
)

type BillStatus string

const (
	Open   BillStatus = "open"
	Closed BillStatus = "closed"
)

type LineItem struct {
	Id        string    `gorm:"type:uuid;primaryKey"`
	BillId    string    `gorm:"type:uuid;index"`
	Name      string    `gorm:"not null"`
	Amount    float64   `gorm:"type:decimal(10,2)"`
	CreatedAt time.Time `gorm:"type:timestamp with time zone;not null"`
	Bill      Bill      `gorm:"foreignKey:BillId;references:Id"`
}

type Bill struct {
	Id        string     `gorm:"type:uuid;primaryKey"`
	Status    BillStatus `gorm:"not null"`
	Currency  Currency   `gorm:"not null"`
	Name      string     `gorm:"not null"`
	Total     float64    `gorm:"type:decimal(10,2)"`
	LineItems []LineItem `gorm:"foreignKey:BillId;references:Id"`
	CreatedAt time.Time  `gorm:"type:timestamp with time zone;not null"`
	ClosedAt  time.Time  `gorm:"type:timestamp with time zone;default:null"`
}
