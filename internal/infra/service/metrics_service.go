package service

import (
	"github.com/gvillela7/fretefacil/internal/infra/entity"
	"github.com/gvillela7/fretefacil/internal/infra/repository"
	"time"
)

type MetricsServiceInterface interface {
	GetStatistics(lastQuote string) (entity.MetricsResponseData, error)
}
type MetricsService struct {
	repoMetrics repository.MetricsRepository
}

func NewMetricsService(repoMetrics *repository.MetricsRepository) *MetricsService {
	return &MetricsService{
		repoMetrics: *repoMetrics,
	}
}

func (ms *MetricsService) GetStatistics(lastQuote string) (entity.MetricsResponseData, error) {
	layout := "2006-01-02"
	parsedTime, _ := time.Parse(layout, lastQuote)

	result, err := ms.repoMetrics.NumberOfResultsPerCarrier(parsedTime)
	if err != nil {
		return entity.MetricsResponseData{}, err
	}
	maxPrice, err := ms.repoMetrics.MaxPrice()
	if err != nil {
		return entity.MetricsResponseData{}, err
	}
	minPrice, err := ms.repoMetrics.MinPrice()
	if err != nil {
		return entity.MetricsResponseData{}, err
	}

	data := entity.MetricsResponseData{
		Metrics:      result,
		HighestPrice: maxPrice,
		LowestPrice:  minPrice,
	}

	return data, nil
}
