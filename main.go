package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/AktotyOmar240956/Assignment2/internal/api"
	"github.com/AktotyOmar240956/Assignment2/internal/model"
	"github.com/AktotyOmar240956/Assignment2/internal/store"
	"github.com/google/uuid"
)

func main() {
	taskStore := store.NewTaskStore()
	server := api.NewServer(taskStore)

	taskQueue := make(chan *model.Task, 10)

	stopMonitoring := make(chan struct{})

	for i := 1; i <= 2; i++ {
		go func(id int) {
			for task := range taskQueue {
				taskStore.UpdateStatus(task.ID, model.IN_PROGRESS)
				log.Printf("Worker %d started task %s\n", id, task.ID)

				// Имитация работы
				time.Sleep(2 * time.Second)

				taskStore.UpdateStatus(task.ID, model.DONE)
				log.Printf("Worker %d completed task %s\n", id, task.ID)
			}
			log.Printf("Worker %d stopped\n", id)
		}(i)
	}
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				pending, inProgress, done := 0, 0, 0
				for _, task := range taskStore.GetAll() {
					switch task.Status {
					case model.PENDING:
						pending++
					case model.IN_PROGRESS:
						inProgress++
					case model.DONE:
						done++
					}
				}
				log.Printf("Monitoring: PENDING=%d, IN_PROGRESS=%d, DONE=%d\n",
					pending, inProgress, done)
			case <-stopMonitoring:
				log.Println("Monitoring worker stopped")
				return
			}
		}
	}()

	http.HandleFunc("/tasks", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			var payload struct {
				Payload string `json:"payload"`
			}
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				http.Error(w, "Invalid payload", http.StatusBadRequest)
				return
			}

			task := &model.Task{
				ID:      uuid.New().String(),
				Payload: payload.Payload,
				Status:  model.PENDING,
			}

			taskStore.Add(task)
			taskQueue <- task
			server.IncrementSubmitted()

			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(map[string]string{"id": task.ID})
		} else if r.Method == http.MethodGet {
			server.GetAllTasksHandler(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/stats", server.GetStatsHandler)

	srv := &http.Server{
		Addr:    ":8080",
		Handler: nil,
	}
	go func() {
		log.Println("Server started on :8080")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("ListenAndServe(): %v", err)
		}
	}()
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit
	log.Println("Shutting down server...")
	close(stopMonitoring)
	close(taskQueue)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server Shutdown Failed:%+v", err)
	}

	log.Println("Server stopped gracefully")
}
