package cep

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/rodrigocavalhero/cep-gcr/internal/domain"
)

type LocationProvider interface {
	GetLocation(ctx context.Context, zipcode string) (string, error)
}

type ViaCEPClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewViaCEPClient(baseURL string) *ViaCEPClient {
	if baseURL == "" {
		baseURL = "https://viacep.com.br/ws"
	}

	return &ViaCEPClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

type viaCEPResponse struct {
	Localidade string       `json:"localidade"`
	UF         string       `json:"uf"`
	Erro       flexibleBool `json:"erro"`
}

type flexibleBool bool

func (fb *flexibleBool) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		*fb = false
		return nil
	}

	var asBool bool
	if err := json.Unmarshal(data, &asBool); err == nil {
		*fb = flexibleBool(asBool)
		return nil
	}

	var asString string
	if err := json.Unmarshal(data, &asString); err == nil {
		*fb = flexibleBool(asString == "true")
		return nil
	}

	return fmt.Errorf("invalid erro field: %s", string(data))
}

func (c *ViaCEPClient) GetLocation(ctx context.Context, zipcode string) (string, error) {
	url := fmt.Sprintf("%s/%s/json/", c.baseURL, zipcode)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", fmt.Errorf("create viacep request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("call viacep: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("viacep returned status %d", resp.StatusCode)
	}

	var payload viaCEPResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return "", fmt.Errorf("decode viacep response: %w", err)
	}

	if bool(payload.Erro) || payload.Localidade == "" {
		return "", domain.ErrZipcodeNotFound
	}

	return fmt.Sprintf("%s, %s, Brazil", payload.Localidade, payload.UF), nil
}
