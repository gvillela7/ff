package service

import (
	"bytes"
	"encoding/json"
	"errors"
	config "github.com/gvillela7/fretefacil/configs"
	"github.com/gvillela7/fretefacil/internal/infra/entity"
	"github.com/gvillela7/fretefacil/internal/util"
	"net/http"
	"strconv"
)

func (s *QuoteService) GetQuotesApiSimulate(volumes []entity.VolumesSimulate, quote *entity.QuoteReceive) (*entity.SimulateResponse, error) {
	var simulate entity.SimulateRequest
	cfg := config.GetFreteFacilConfig()

	zipcode, _ := strconv.Atoi(util.ReplaceString(quote.Recipient.Address.Zipcode))
	simulate.Recipient.Zipcode = zipcode

	simulate.Dispatchers = []entity.Dispatchers{
		{
			RegisteredNumber: cfg.RegisteredNumber,
			Zipcode:          zipcode,
			Volumes:          volumes,
		},
	}
	simulate.Shipper.RegisteredNumber = cfg.RegisteredNumber
	simulate.Shipper.Token = cfg.Token
	simulate.Shipper.PlatformCode = cfg.PlatformCode
	simulate.SimulationType = []int{0}

	jsonData, err := json.Marshal(simulate)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest(
		"POST",
		"https://sp.freterapido.com/api/v3/quote/simulate",
		bytes.NewBuffer(jsonData),
	)
	if err != nil {
		return nil, err
	}

	req.Header.Add("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusOK {
		var response entity.SimulateResponse
		if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
			return nil, err
		}
		return &response, nil
	}
	return nil, errors.New(resp.Status)
}
