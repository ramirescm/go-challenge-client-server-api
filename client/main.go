package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
)

type StockPriceResponse struct {
	Bid string `json:"bid"`
}

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("Nenhum .env carregado, usando variáveis do sistema")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()

	pair := "USD-BRL"
	url := os.Getenv("API") + "/cotacao?pair=" + pair
	log.Println("Buscando.. ", pair, url)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		log.Fatal("Erro criando requisição:", err)
	}

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Fatal("Erro chamando servidor:", err)
	}
	defer res.Body.Close()

	fmt.Println("Status code:", res.StatusCode)

	var c StockPriceResponse
	if err := json.NewDecoder(res.Body).Decode(&c); err != nil {
		log.Fatal("Erro decodificando resposta:", err)
	}

	if err := saveToFile(c.Bid); err != nil {
		log.Fatal("Erro salvando arquivo:", err)
	}

	fmt.Println("Cotação salva com sucesso:", c.Bid)
}

func saveToFile(bid string) error {
	file, err := os.OpenFile("cotacao.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	layout := "02/01/2006 15:04:05"
	_, err = file.WriteString(fmt.Sprintf("Dólar: %s, Data: %s\n", bid, time.Now().Format(layout)))
	return err
}
