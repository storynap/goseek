//go:build integration

package deepseek_test

import (
	"context"
	"os"
	"testing"

	deepseek "github.com/storynap/goseek"
)

func TestIntegrationListModels(t *testing.T) {
	apiKey := os.Getenv("DEEPSEEK_API_KEY")
	if apiKey == "" {
		t.Skip("DEEPSEEK_API_KEY is not set")
	}

	client, err := deepseek.NewClient(apiKey)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	response, err := client.ListModels(context.Background())
	if err != nil {
		t.Fatalf("ListModels() error = %v", err)
	}

	if len(response.Data) == 0 {
		t.Fatal("ListModels() returned no models")
	}
}
