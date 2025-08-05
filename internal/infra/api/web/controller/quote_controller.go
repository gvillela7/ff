package controller

import (
	"github.com/gvillela7/fretefacil/internal/data/response"
	"github.com/gvillela7/fretefacil/internal/infra/service"
	"net/http"
)

type QuoteController struct {
	service service.QuoteService
}

func NewQuoteController(service *service.QuoteService) *QuoteController {
	return &QuoteController{
		service: *service,
	}
}

func (c *QuoteController) Create(w http.ResponseWriter, r *http.Request) {
	result, err := c.service.Create(w, r)
	if err != nil {
		return
	}
	response.HttpResponse(w, http.StatusCreated, "Success", result)
}
