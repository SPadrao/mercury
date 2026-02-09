package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"

	amqp "github.com/rabbitmq/amqp091-go"
)

type PriceRequest struct {
	SKU   string  `json:"sku"`
	Price float64 `json:"price"`
}

type StockRequest struct {
	SKU   string `json:"sku"`
	Stock int    `json:"stock"`
}

var ch *amqp.Channel

func priceUpdate(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" && r.Method != "PUT" {
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	var raw map[string]interface{}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	
	if err := decoder.Decode(&raw); err != nil {
		http.Error(w, `{"error":"invalid json"}`, http.StatusBadRequest)
		return
	}

	if len(raw) != 2 {
		http.Error(w, `{"error":"invalid fields"}`, http.StatusBadRequest)
		return
	}

	sku, skuOk := raw["sku"].(string)
	price, priceOk := raw["price"].(float64)

	if !skuOk || !priceOk {
		http.Error(w, `{"error":"invalid field types"}`, http.StatusBadRequest)
		return
	}

	if sku == "" || price <= 0 {
		http.Error(w, `{"error":"invalid data"}`, http.StatusUnprocessableEntity)
		return
	}

	req := PriceRequest{SKU: sku, Price: price}

	body, _ := json.Marshal(req)
	ch.PublishWithContext(context.Background(), "", "price_updates", false, false, amqp.Publishing{
		ContentType: "application/json",
		Body:        body,
	})

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func stockUpdate(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" && r.Method != "PUT" {
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	var raw map[string]interface{}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	
	if err := decoder.Decode(&raw); err != nil {
		http.Error(w, `{"error":"invalid json"}`, http.StatusBadRequest)
		return
	}

	if len(raw) != 2 {
		http.Error(w, `{"error":"invalid fields"}`, http.StatusBadRequest)
		return
	}

	sku, skuOk := raw["sku"].(string)
	stock, stockOk := raw["stock"].(float64)

	if !skuOk || !stockOk {
		http.Error(w, `{"error":"invalid field types"}`, http.StatusBadRequest)
		return
	}

	if sku == "" || stock < 0 {
		http.Error(w, `{"error":"invalid data"}`, http.StatusUnprocessableEntity)
		return
	}

	req := StockRequest{SKU: sku, Stock: int(stock)}

	body, _ := json.Marshal(req)
	ch.PublishWithContext(context.Background(), "", "stock_updates", false, false, amqp.Publishing{
		ContentType: "application/json",
		Body:        body,
	})

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func main() {
	conn, err := amqp.Dial("amqp://guest:guest@rabbitmq:5672/")
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	ch, err = conn.Channel()
	if err != nil {
		log.Fatal(err)
	}
	defer ch.Close()

	ch.QueueDeclare("price_updates", true, false, false, false, nil)
	ch.QueueDeclare("stock_updates", true, false, false, false, nil)

	http.HandleFunc("/price_update", priceUpdate)
	http.HandleFunc("/stock_update", stockUpdate)
	
	log.Println("API rodando na porta 8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}