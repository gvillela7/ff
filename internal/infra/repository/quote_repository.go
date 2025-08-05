package repository

import (
	"github.com/gvillela7/fretefacil/internal/infra/entity"
	"gorm.io/gorm"
	"strconv"
	"time"
)

type QuoteRepositoryInterface interface {
	Create() error
	GetCategory(idCategory int) (string, error)
}
type QuoteRepository struct {
	db *gorm.DB
}

func NewQuoteRepository(db *gorm.DB) *QuoteRepository {
	return &QuoteRepository{
		db: db,
	}
}

func (r *QuoteRepository) Create(simulate *entity.SimulateResponse) (bool, error) {

	for _, offer := range simulate.Dispatchers[0].Offers {
		var metrics entity.Metrics
		number, _ := strconv.Atoi(offer.Carrier.RegisteredNumber)
		metrics.Name = offer.Carrier.Name
		metrics.RegisteredNumber = int64(number)
		metrics.StateInscription = offer.Carrier.StateInscription
		metrics.Reference = offer.Carrier.Reference
		metrics.CompanyName = offer.Carrier.CompanyName
		metrics.CostPrice = offer.CostPrice
		metrics.FinalPrice = offer.FinalPrice
		metrics.CreatedAt = time.Now()
		if err := r.db.Create(&metrics).Error; err != nil {
			return false, err
		}
	}
	return true, nil
}

func (r *QuoteRepository) GetCategory(idCategory int) (string, error) {
	var category string
	err := r.db.Table("categories").Where("id = ?", idCategory).Select("name").Row().Scan(&category)
	return category, err
}
