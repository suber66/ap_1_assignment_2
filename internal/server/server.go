package server

import (
	"encoding/json"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/suber66/ap_1_assignment_2/internal/model"
	"github.com/suber66/ap_1_assignment_2/internal/store"
)

type Server struct {
	store     *store.Store[string, string]
	mux       *http.ServeMux
	requests  *atomic.Int64
	handler   http.Handler
	startedAt time.Time
}

func New(s *store.Store[string, string], req *atomic.Int64) *Server {
	server := &Server{
		store:     s,
		requests:  req,
		mux:       http.NewServeMux(),
		startedAt: time.Now(),
	}
	server.routes()
	return server
}

func (s *Server) routes() {
	s.mux.HandleFunc("POST /data", s.createPair)
	s.mux.HandleFunc("GET /data", s.getPairs)
	s.mux.HandleFunc("GET /data/{key}", s.findPair)
	s.mux.HandleFunc("DELETE /data/{key}", s.deletePair)
	s.mux.HandleFunc("GET /stats", s.checkStats)
	s.handler = s.countRequests(s.mux)
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.handler.ServeHTTP(w, r)
}

func (s *Server) createPair(w http.ResponseWriter, r *http.Request) {
	var pair model.Json

	if err := json.NewDecoder(r.Body).Decode(&pair); err != nil {
		http.Error(w, "Wrong JSON body", http.StatusBadRequest)
		return
	}

	s.store.Set(pair.Key, pair.Value)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(pair)
}

func (s *Server) getPairs(w http.ResponseWriter, r *http.Request) {
	list := make([]model.Json, 0, len(s.store.Snapshot()))

	for k, v := range s.store.Snapshot() {
		list = append(list, model.Json{Key: k, Value: v})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(list)
}

func (s *Server) findPair(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")

	v, ok := s.store.Get(key)
	if !ok {
		http.Error(w, "Can't find pair", http.StatusNotFound)
		return
	}

	pair := model.Json{
		Key:   key,
		Value: v,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(pair)
}

func (s *Server) deletePair(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")

	ok := s.store.Delete(key)
	if !ok {
		http.Error(w, "Can't find pair", http.StatusNotFound)
		return
	}

	w.Header()
}

func (s *Server) countRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.requests.Add(1)

		next.ServeHTTP(w, r)
	})
}

func (s *Server) checkStats(w http.ResponseWriter, r *http.Request) {
	resp := model.StatsResponse{
		Requests:      s.requests.Load(),
		Keys:          int64(len(s.store.Snapshot())),
		UptimeSeconds: int64(time.Since(s.startedAt).Seconds()),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
