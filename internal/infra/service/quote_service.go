package service

import (
	"encoding/json"
	"github.com/gvillela7/fretefacil/internal/infra/entity"
	"github.com/gvillela7/fretefacil/internal/infra/repository"
	"net/http"
)

type QuoteServiceInterface interface {
	GetQuotesApiSimulate() (*entity.SimulateRequest, error)
	GetCategory(idCategory int) (string, error)
}
type QuoteService struct {
	repo repository.QuoteRepository
}

func NewQuoteService(repo *repository.QuoteRepository) *QuoteService {
	return &QuoteService{
		repo: *repo,
	}
}

func (s *QuoteService) Create(w http.ResponseWriter, r *http.Request) (*entity.QuoteResponse, error) {
	var quote entity.QuoteReceive

	err := json.NewDecoder(r.Body).Decode(&quote)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return nil, err
	}
	var volumes []entity.VolumesSimulate

	for _, volume := range quote.Volumes {
		if volume.Category == 0 {
			http.Error(w, "Invalid volume data", http.StatusBadRequest)
			return nil, err
		}
		// estou ignorando o erro por se tratar de um desafio, mas o ideal seria tratar o erro
		cat, _ := s.GetCategory(volume.Category)
		volumes = append(volumes, entity.VolumesSimulate{
			Category:      cat,
			Height:        volume.Height,
			Length:        volume.Length,
			Width:         volume.Width,
			UnitaryWeight: volume.UnitaryWeight,
			UnitaryPrice:  volume.UnitaryPrice,
			Sku:           volume.Sku,
			Amount:        volume.Amount,
		})
	}

	simulate, err := s.GetQuotesApiSimulate(volumes, &quote)
	if err != nil {
		http.Error(w, "Error getting quotes", http.StatusInternalServerError)
		return nil, err
	}
	result, err := s.repo.Create(simulate)
	if err != nil {
		return nil, err
	}
	var quoteResponse entity.QuoteResponse
	if result {
		quoteResponse.Carrier = make([]entity.CarrierResponse, len(simulate.Dispatchers[0].Offers))
		for i, s := range simulate.Dispatchers[0].Offers {
			quoteResponse.Carrier[i].Name = s.Carrier.Name
			quoteResponse.Carrier[i].Service = s.Service
			quoteResponse.Carrier[i].Deadline = s.CarrierOriginalDeliveryTime.Days
			quoteResponse.Carrier[i].Price = s.FinalPrice
		}
	}
	return &quoteResponse, nil
}

func (s *QuoteService) GetStatistics() (string, error) {
	// Implement the logic to get statistics
	return "Statistics data", nil
}

func (s *QuoteService) GetCategory(idCategory int) (string, error) {
	category, err := s.repo.GetCategory(idCategory)
	if err != nil {
		return "", err
	}
	return category, nil
}
