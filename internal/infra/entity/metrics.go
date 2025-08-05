package entity

import (
	"gorm.io/gorm"
	"time"
)

type Metrics struct {
	gorm.Model
	ID               int64      `gorm:"primaryKey;autoIncrement;not null" json:"id"`
	Name             string     `gorm:"name"`
	RegisteredNumber int64      `gorm:"registered_number"`
	StateInscription string     `gorm:"state_inscription"`
	Reference        int        `gorm:"reference"`
	CompanyName      string     `gorm:"company_name"`
	CostPrice        float64    `gorm:"cost_price"`
	FinalPrice       float64    `gorm:"final_price"`
	CreatedAt        time.Time  `gorm:"created_at;default:CURRENT_TIMESTAMP"`
	UpdatedAt        *time.Time `gorm:"updated_at;default:NULL" json:"-"`
	DeletedAt        *time.Time `gorm:"deleted_at;default:NULL" json:"-"`
}

type MetricsResponseData struct {
	HighestPrice MaxPrice          `json:"highest_price"`
	LowestPrice  MinPrice          `json:"lowest_price"`
	Metrics      []MetricsResponse `json:"metrics"`
}

type MetricsResponse struct {
	Quantity     int     `json:"quantity"`
	Reference    int     `json:"reference"`
	CompanyName  string  `json:"company_name"`
	TotalPrice   float64 `json:"total_price"`
	AveragePrice float64 `json:"average_price"`
}
type MaxPrice struct {
	CompanyName string  `json:"company_name"`
	Reference   int     `json:"reference"`
	MaxPrice    float64 `json:"max_price"`
}

type MinPrice struct {
	CompanyName string  `json:"company_name"`
	Reference   int     `json:"reference"`
	MinPrice    float64 `json:"min_price"`
}
