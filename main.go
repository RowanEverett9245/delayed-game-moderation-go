package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
)

const queueName = "moderation-followups"

func main() {
	client, err := NewInfraiClient()
	if err != nil {
		log.Fatal(err)
	}
	if err := client.createQueue(queueName); err != nil {
		log.Fatal(err)
	}
	jobID, err := client.createCron("http://localhost:8080/follow-up")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("scheduled hourly follow-up:", jobID)

	server := &http.Server{Addr: ":8080"}
	http.HandleFunc("/events", eventHandler(client))
	http.HandleFunc("/follow-up", followUpHandler)
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-stop
		if err := server.Shutdown(context.Background()); err != nil {
			log.Printf("shut down HTTP server: %v", err)
		}
	}()
	defer func() {
		if err := client.deleteCron(jobID); err != nil {
			log.Printf("delete cron %s: %v", jobID, err)
		}
		if err := client.deleteQueue(queueName); err != nil {
			log.Printf("delete queue %s: %v", queueName, err)
		}
	}()

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

func eventHandler(client *InfraiClient) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST required", http.StatusMethodNotAllowed)
			return
		}
		var event LiveEvent
		if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
			http.Error(w, "invalid event", http.StatusBadRequest)
			return
		}
		decision := decideModeration(event)
		if err := scheduleFollowUp(client, decision); err != nil {
			_ = client.capture(map[string]any{"exception": err.Error()})
			http.Error(w, "follow-up unavailable", http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(decision)
	}
}

func followUpHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
