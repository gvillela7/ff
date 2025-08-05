//go:build wireinject
// +build wireinject

package wire

import (
	"github.com/gvillela7/fretefacil/internal/infra/api/web/controller"
	"github.com/gvillela7/fretefacil/internal/infra/repository"
	"github.com/gvillela7/fretefacil/internal/infra/service"
	"gorm.io/gorm"

	"github.com/google/wire"
)

func NewQuoteController(db *gorm.DB) *controller.QuoteController {
	wire.Build(
		repository.NewQuoteRepository,
		service.NewQuoteService,
		controller.NewQuoteController,
	)
	return &controller.QuoteController{}
}

func NewMetricsController(db *gorm.DB) *controller.MetricsController {
	wire.Build(
		repository.NewMetricsRepository,
		service.NewMetricsService,
		controller.NewMetricsController,
	)
	return &controller.MetricsController{}
}
