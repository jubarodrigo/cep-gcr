package cep_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rodrigocavalhero/cep-gcr/internal/cep"
	"github.com/rodrigocavalhero/cep-gcr/internal/domain"
)

func TestViaCEPClient_GetLocation(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"localidade": "São Paulo",
				"uf":         "SP",
				"erro":       false,
			})
		}))
		t.Cleanup(server.Close)

		client := cep.NewViaCEPClient(server.URL)
		location, err := client.GetLocation(context.Background(), "01310100")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if location != "São Paulo, SP, Brazil" {
			t.Fatalf("location = %q, want %q", location, "São Paulo, SP, Brazil")
		}
	})

	t.Run("not found with string erro", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"erro":"true"}`))
		}))
		t.Cleanup(server.Close)

		client := cep.NewViaCEPClient(server.URL)
		_, err := client.GetLocation(context.Background(), "99999999")
		if err != domain.ErrZipcodeNotFound {
			t.Fatalf("error = %v, want %v", err, domain.ErrZipcodeNotFound)
		}
	})

	t.Run("not found", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"erro": true,
			})
		}))
		t.Cleanup(server.Close)

		client := cep.NewViaCEPClient(server.URL)
		_, err := client.GetLocation(context.Background(), "99999999")
		if err != domain.ErrZipcodeNotFound {
			t.Fatalf("error = %v, want %v", err, domain.ErrZipcodeNotFound)
		}
	})
}
