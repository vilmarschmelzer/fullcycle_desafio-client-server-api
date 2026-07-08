package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type AwesomeAPIResponse struct {
	USDBRL struct {
		Bid string `json:"bid"`
	} `json:"USDBRL"`
}

type CotacaoResponse struct {
	Bid string `json:"cotacao"`
}

type Server struct {
	db *sql.DB
}

func main() {
	db, err := sql.Open("sqlite3", "./cotacoes.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := createTable(db); err != nil {
		log.Fatal(err)
	}

	srv := &Server{db: db}

	http.HandleFunc("/cotacao", srv.handleCotacao)

	log.Println("Servidor rodando na porta 8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func createTable(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS cotacoes (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		bid TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)`)
	return err
}

func (s *Server) handleCotacao(w http.ResponseWriter, r *http.Request) {
	bid, err := fetchCotacao(r.Context())
	if err != nil {
		log.Printf("Erro ao obter cotação da API: %v", err)
		http.Error(w, "Erro ao obter cotação", http.StatusRequestTimeout)
		return
	}

	if err := saveCotacao(r.Context(), s.db, bid); err != nil {
		log.Printf("Erro ao persistir cotação: %v", err)
	}

	result := CotacaoResponse{Bid: bid}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func fetchCotacao(ctx context.Context) (string, error) {
	ctxAPI, cancel := context.WithTimeout(ctx, 200*time.Millisecond)
	defer cancel()

	req, err := http.NewRequestWithContext(ctxAPI, "GET", "https://economia.awesomeapi.com.br/json/last/USD-BRL", nil)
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

	var apiResp AwesomeAPIResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return "", err
	}

	return apiResp.USDBRL.Bid, nil
}

func saveCotacao(ctx context.Context, db *sql.DB, bid string) error {
	ctxDB, cancel := context.WithTimeout(ctx, 10*time.Millisecond)
	defer cancel()

	_, err := db.ExecContext(ctxDB, "INSERT INTO cotacoes (bid) VALUES (?)", bid)
	return err
}
