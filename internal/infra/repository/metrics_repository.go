package repository

import (
	"github.com/gvillela7/fretefacil/internal/infra/entity"
	"gorm.io/gorm"
	"time"
)

type MetricsRepositoryInterface interface {
	NumberOfResultsPerCarrier(lastQuote time.Time) ([]entity.MetricsResponse, error)
	MaxPrice() (entity.MaxPrice, error)
	MinPrice() (entity.MinPrice, error)
}
type MetricsRepository struct {
	db *gorm.DB
}

func NewMetricsRepository(db *gorm.DB) *MetricsRepository {
	return &MetricsRepository{
		db: db,
	}
}

func (r *MetricsRepository) NumberOfResultsPerCarrier(createdAt time.Time) ([]entity.MetricsResponse, error) {
	var results []entity.MetricsResponse

	query := r.db.Table("metrics").
		Select(
			"reference, company_name, COUNT(id) as quantity, " +
				"SUM(final_price) as total_price, " +
				"AVG(final_price) as average_price",
		)

	dateStr := createdAt.Format("2006-01-02")
	if createdAt.IsZero() {
		dateStr = time.Now().Format("2006-01-02")
	}
	query = query.Where("DATE(created_at) = ?", dateStr)
	query = query.Group("reference, company_name").Order("company_name")

	if err := query.Find(&results).Error; err != nil {
		return nil, err
	}
	return results, nil
}

func (r *MetricsRepository) MaxPrice() (entity.MaxPrice, error) {
	var maxPrice entity.MaxPrice

	query := r.db.Table("metrics").Select("company_name, reference, max(final_price) as max_price").
		Where("deleted_at IS NULL").Group("reference, company_name").Limit(1).Find(&maxPrice)
	if query.Error != nil {
		return entity.MaxPrice{}, query.Error
	}
	return maxPrice, nil
}

func (r *MetricsRepository) MinPrice() (entity.MinPrice, error) {
	var minPrice entity.MinPrice

	query := r.db.Table("metrics").Select("company_name, reference, min(final_price) as min_price").
		Where("deleted_at IS NULL").Group("reference, company_name").Limit(1).Find(&minPrice)
	if query.Error != nil {
		return entity.MinPrice{}, query.Error
	}
	return minPrice, nil
}
