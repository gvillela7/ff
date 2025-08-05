package controller

import (
	"github.com/gvillela7/fretefacil/internal/data/response"
	"github.com/gvillela7/fretefacil/internal/infra/service"
	"net/http"
)

type MetricsController struct {
	service service.MetricsService
}

func NewMetricsController(serviceMetrics *service.MetricsService) *MetricsController {
	return &MetricsController{
		service: *serviceMetrics,
	}
}

func (m *MetricsController) GetMetrics(w http.ResponseWriter, r *http.Request) {
	lastQuote := r.URL.Query().Get("last_quotes")

	result, err := m.service.GetStatistics(lastQuote)
	if err != nil {
		return
	}
	response.HttpResponse(w, http.StatusOK, "Success", result)
}
