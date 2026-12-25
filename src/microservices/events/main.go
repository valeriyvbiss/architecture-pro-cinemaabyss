package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/segmentio/kafka-go"
)

type Event struct {
	ID        string      `json:"id"`
	Type      string      `json:"type"`
	Timestamp string      `json:"timestamp"`
	Payload   interface{} `json:"payload"`
}

type EventResponse struct {
	Status    string `json:"status"`
	Partition int    `json:"partition"`
	Offset    int64  `json:"offset"`
	Event     Event  `json:"event"`
}

type MovieEvent struct {
	MovieID     int      `json:"movie_id"`
	Title       string   `json:"title"`
	Action      string   `json:"action"`
	UserID      int      `json:"user_id,omitempty"`
	Rating      float64  `json:"rating,omitempty"`
	Genres      []string `json:"genres,omitempty"`
	Description string   `json:"description,omitempty"`
}

type UserEvent struct {
	UserID    int    `json:"user_id"`
	Username  string `json:"username,omitempty"`
	Email     string `json:"email,omitempty"`
	Action    string `json:"action"`
	Timestamp string `json:"timestamp"`
}

type PaymentEvent struct {
	PaymentID  int     `json:"payment_id"`
	UserID     int     `json:"user_id"`
	Amount     float64 `json:"amount"`
	Status     string  `json:"status"`
	Timestamp  string  `json:"timestamp"`
	MethodType string  `json:"method_type,omitempty"`
}

var kafkaBrokers string

func main() {
	kafkaBrokers = getEnv("KAFKA_BROKERS", "kafka:9092")

	// Запуск consumer'ов
	go consumeEvents("movie-events")
	go consumeEvents("user-events")
	go consumeEvents("payment-events")

	// HTTP handlers
	http.HandleFunc("/api/events/health", healthHandler)
	http.HandleFunc("/api/events/movie", movieEventHandler)
	http.HandleFunc("/api/events/user", userEventHandler)
	http.HandleFunc("/api/events/payment", paymentEventHandler)

	port := getEnv("PORT", "8082")
	log.Printf("Events Service started on port %s", port)
	log.Printf("Kafka Brokers: %s", kafkaBrokers)

	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{"status": true})
}

func movieEventHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, `{"error":"Method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	var event MovieEvent
	if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
		http.Error(w, `{"error":"Invalid request body"}`, http.StatusBadRequest)
		return
	}

	eventData := Event{
		ID:        generateEventID("movie", fmt.Sprintf("%d", event.MovieID)),
		Type:      "movie",
		Timestamp: time.Now().Format(time.RFC3339),
		Payload:   event,
	}

	partition, offset, err := publishEvent("movie-events", eventData)
	if err != nil {
		log.Printf("Error publishing movie event: %v", err)
		http.Error(w, `{"error":"Failed to publish event"}`, http.StatusInternalServerError)
		return
	}

	log.Printf("Movie event published: id=%s, movie_id=%d, action=%s", eventData.ID, event.MovieID, event.Action)

	response := EventResponse{
		Status:    "success",
		Partition: partition,
		Offset:    offset,
		Event:     eventData,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

func userEventHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, `{"error":"Method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	var event UserEvent
	if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
		http.Error(w, `{"error":"Invalid request body"}`, http.StatusBadRequest)
		return
	}

	eventData := Event{
		ID:        generateEventID("user", fmt.Sprintf("%d", event.UserID)),
		Type:      "user",
		Timestamp: time.Now().Format(time.RFC3339),
		Payload:   event,
	}

	partition, offset, err := publishEvent("user-events", eventData)
	if err != nil {
		log.Printf("Error publishing user event: %v", err)
		http.Error(w, `{"error":"Failed to publish event"}`, http.StatusInternalServerError)
		return
	}

	log.Printf("User event published: id=%s, user_id=%d, action=%s", eventData.ID, event.UserID, event.Action)

	response := EventResponse{
		Status:    "success",
		Partition: partition,
		Offset:    offset,
		Event:     eventData,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

func paymentEventHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, `{"error":"Method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	var event PaymentEvent
	if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
		http.Error(w, `{"error":"Invalid request body"}`, http.StatusBadRequest)
		return
	}

	eventData := Event{
		ID:        generateEventID("payment", fmt.Sprintf("%d", event.PaymentID)),
		Type:      "payment",
		Timestamp: time.Now().Format(time.RFC3339),
		Payload:   event,
	}

	partition, offset, err := publishEvent("payment-events", eventData)
	if err != nil {
		log.Printf("Error publishing payment event: %v", err)
		http.Error(w, `{"error":"Failed to publish event"}`, http.StatusInternalServerError)
		return
	}

	log.Printf("Payment event published: id=%s, payment_id=%d, status=%s", eventData.ID, event.PaymentID, event.Status)

	response := EventResponse{
		Status:    "success",
		Partition: partition,
		Offset:    offset,
		Event:     eventData,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

func publishEvent(topic string, event Event) (int, int64, error) {
	writer := &kafka.Writer{
		Addr:     kafka.TCP(kafkaBrokers),
		Topic:    topic,
		Balancer: &kafka.LeastBytes{},
	}
	defer writer.Close()

	value, err := json.Marshal(event)
	if err != nil {
		return 0, 0, fmt.Errorf("marshal error: %w", err)
	}

	msg := kafka.Message{
		Key:   []byte(event.ID),
		Value: value,
	}

	err = writer.WriteMessages(context.Background(), msg)
	if err != nil {
		return 0, 0, fmt.Errorf("kafka write error: %w", err)
	}

	// Kafka Writer не возвращает partition/offset напрямую
	// Для MVP возвращаем 0
	return 0, 0, nil
}

func consumeEvents(topic string) {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  []string{kafkaBrokers},
		Topic:    topic,
		GroupID:  "events-service-consumer",
		MinBytes: 1,
		MaxBytes: 10e6,
	})
	defer reader.Close()

	log.Printf("Consumer started for topic: %s", topic)

	for {
		msg, err := reader.ReadMessage(context.Background())
		if err != nil {
			log.Printf("Error reading from topic %s: %v", topic, err)
			time.Sleep(time.Second)
			continue
		}

		var event Event
		if err := json.Unmarshal(msg.Value, &event); err != nil {
			log.Printf("Error unmarshaling event from topic %s: %v", topic, err)
			continue
		}

		log.Printf("Consumed event from topic [%s]: id=%s, type=%s, timestamp=%s",
			topic, event.ID, event.Type, event.Timestamp)
	}
}

func generateEventID(eventType, id string) string {
	return fmt.Sprintf("%s-%s-%d", eventType, id, time.Now().UnixNano())
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
