package server

import (
	"encoding/json"
	"game-engine/api/constant"
	"game-engine/engine"
	"net/http"
)

type Server struct {
	processor *engine.Processor
}

type Payload struct {
	UserID   int    `json:"userId"`
	Response string `json:"response"`
}

func NewServer(p *engine.Processor) *Server {
	return &Server{processor: p}
}

func (s *Server) Start() error {
	http.HandleFunc("/submit", s.handleResponse)
	return http.ListenAndServe("localhost:3000", nil)
}

func (s *Server) handleResponse(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Only POST allowed", http.StatusMethodNotAllowed)
		return
	}

	var req Payload
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if req.UserID == 0 || (req.Response != constant.UserResponseCorrect && req.Response != constant.UserResponseInCorrect) {
		http.Error(w, "Invalid payload", http.StatusBadRequest)
		return
	}

	ok := s.processor.Enqueue(engine.Payload{
		UserID:   req.UserID,
		Response: req.Response,
	})

	if !ok {
		http.Error(w, "Server busy", http.StatusTooManyRequests)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Queued"))
}
