package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

const (
	cotacaoURL      = "http://localhost:8080/cotacao"
	cotacaoFile     = "cotacao.txt"
	cotacaoTimeout  = 300 * time.Millisecond
	cotacaoFilePerm = 0644
)

type CotacaoResponse struct {
	Bid string `json:"cotacao"`
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx, cancel := context.WithTimeout(context.Background(), cotacaoTimeout)
	defer cancel()

	bid, err := fetchCotacao(ctx)
	if err != nil {
		return fmt.Errorf("failed to fetch cotacao: %w", err)
	}

	if err := saveToFile(bid); err != nil {
		return fmt.Errorf("failed to save cotacao: %w", err)
	}

	fmt.Printf("Cotação salva em %s | Dólar: %s\n", cotacaoFile, bid)
	return nil
}

func fetchCotacao(ctx context.Context) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, cotacaoURL, nil)
	if err != nil {
		return "", err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var result CotacaoResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return "", err
	}

	return result.Bid, nil
}

func saveToFile(bid string) error {
	content := fmt.Sprintf("Dólar: %s", bid)
	return os.WriteFile(cotacaoFile, []byte(content), cotacaoFilePerm)
}
