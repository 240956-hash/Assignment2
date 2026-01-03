package api

import (
	"encoding/json"
	"net/http"
	"sync/atomic"

	"github.com/AktotyOmar240956/Assignment2/internal/model"
	"github.com/AktotyOmar240956/Assignment2/internal/store"
	"github.com/google/uuid"
)

type Server struct {
	Store      *store.TaskStore
	Submitted  uint64
	Completed  uint64
	InProgress uint64
}

func NewServer(s *store.TaskStore) *Server {
	return &Server{
		Store: s,
	}
}

func (srv *Server) CreateTaskHandler(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Payload string `json:"payload"`
	}

	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Invalid payload", http.StatusBadRequest)
		return
	}

	task := &model.Task{
		ID:      uuid.New().String(), // ← uuid теперь работает
		Payload: payload.Payload,
		Status:  model.PENDING,
	}

	srv.Store.Add(task)
	atomic.AddUint64(&srv.Submitted, 1)

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"id": task.ID})
}

func (srv *Server) GetAllTasksHandler(w http.ResponseWriter, r *http.Request) {
	tasks := srv.Store.GetAll()
	json.NewEncoder(w).Encode(tasks)
}

func (srv *Server) IncrementSubmitted() {
	atomic.AddUint64(&srv.Submitted, 1)
}

func (srv *Server) GetStatsHandler(w http.ResponseWriter, r *http.Request) {
	stats := map[string]uint64{
		"submitted":   atomic.LoadUint64(&srv.Submitted),
		"completed":   atomic.LoadUint64(&srv.Completed),
		"in_progress": atomic.LoadUint64(&srv.InProgress),
	}
	json.NewEncoder(w).Encode(stats)
}
