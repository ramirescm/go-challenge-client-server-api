package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
	_ "github.com/mattn/go-sqlite3"
)

type handler struct {
	db *sql.DB
}

type StockPriceResponse struct {
	Bid string `json:"bid"`
}

type APIResponse struct {
	USDBRL StockPrice `json:"USDBRL"`
}

type StockPrice struct {
	Code       string `json:"code"`
	Codein     string `json:"codein"`
	Name       string `json:"name"`
	High       string `json:"high"`
	Low        string `json:"low"`
	VarBid     string `json:"varBid"`
	PctChange  string `json:"pctChange"`
	Bid        string `json:"bid"`
	Ask        string `json:"ask"`
	Timestamp  string `json:"timestamp"`
	CreateDate string `json:"create_date"`
}

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("Nenhum .env carregado, usando variáveis do sistema")
	}

	db, err := sql.Open("sqlite3", "./cotacoes.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	createTable(db)

	api := handler{db}

	http.HandleFunc("/cotacao", api.cotacaoHandler)

	serverAddr := ":8080"
	log.Println("Servidor rodando em", serverAddr)
	log.Fatal(http.ListenAndServe(serverAddr, nil))
}

func createTable(db *sql.DB) {
	query := `CREATE TABLE IF NOT EXISTS cotacoes (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		pair TEXT,
		bid TEXT,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	)`
	if _, err := db.Exec(query); err != nil {
		log.Fatal(err)
	}
}

func (h *handler) cotacaoHandler(w http.ResponseWriter, r *http.Request) {
	pair := r.URL.Query().Get("pair")
	if pair == "" {
		http.Error(w, "Par de moedas (pair) é obrigatório, ex: USD-BRL", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	url := fmt.Sprintf(os.Getenv("API_STOCK"), pair, os.Getenv("API_TOKEN"))
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		log.Println("Erro criando request:", err)
		http.Error(w, "Erro criando request", http.StatusInternalServerError)
		return
	}

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Println("Erro executando request:", err)
		http.Error(w, "Erro executando request", http.StatusInternalServerError)
		return
	}
	defer res.Body.Close()

	var result APIResponse
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		log.Println("Erro ao decodificar resposta:", err)
		http.Error(w, "Erro ao processar resposta", http.StatusInternalServerError)
		return
	}

	ctxDB, cancelDB := context.WithTimeout(r.Context(), 10*time.Millisecond)
	defer cancelDB()

	if err := saveCotacao(ctxDB, h.db, result.USDBRL.Code, result.USDBRL.Bid); err != nil {
		log.Println("Erro ao salvar no banco:", err)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(StockPriceResponse{Bid: result.USDBRL.Bid})
}

func saveCotacao(ctx context.Context, db *sql.DB, pair, bid string) error {
	query := `INSERT INTO cotacoes (pair, bid) VALUES (?, ?)`

	ch := make(chan error, 1)
	go func() {
		_, err := db.ExecContext(ctx, query, pair, bid)
		ch <- err
	}()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-ch:
		return err
	}
}
