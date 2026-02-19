package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGraphQLClient_Execute(t *testing.T) {
	tests := []struct {
		name       string
		query      string
		variables  map[string]interface{}
		response   string
		statusCode int
		wantErr    bool
	}{
		{
			name:  "successful query",
			query: "{ hello }",
			response: `{
				"data": {
					"hello": "Hello, World!"
				}
			}`,
			statusCode: http.StatusOK,
			wantErr:    false,
		},
		{
			name:  "graphql error",
			query: "{ invalid }",
			response: `{
				"errors": [
					{
						"message": "field not found"
					}
				]
			}`,
			statusCode: http.StatusOK,
			wantErr:    true,
		},
		{
			name:       "http error",
			query:      "{ hello }",
			response:   `Internal Server Error`,
			statusCode: http.StatusInternalServerError,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.statusCode)
				w.Write([]byte(tt.response))
			}))
			defer server.Close()

			client := NewGraphQLClient(server.URL)

			var result map[string]interface{}
			err := client.Execute(context.Background(), tt.query, tt.variables, &result)

			if tt.wantErr && err == nil {
				t.Error("expected error, got nil")
			}

			if !tt.wantErr && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestGraphQLClient_HealthCheck(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := map[string]interface{}{
			"data": map[string]interface{}{
				"__schema": map[string]interface{}{
					"queryType": map[string]interface{}{
						"name": "Query",
					},
				},
			},
		}
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	client := NewGraphQLClient(server.URL)
	err := client.HealthCheck(context.Background())

	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}
