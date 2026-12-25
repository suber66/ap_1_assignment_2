package server

import (
	"encoding/json"
	"net/http"

	"github.com/suber66/ap_1_assignment_2/internal/model"
	"github.com/suber66/ap_1_assignment_2/internal/store"
)

type Server struct {
	store *store.Store
	mux   *http.ServeMux
}

func New(s *store.Store) *Server {
	server := &Server{
		store: s,
		mux:   http.NewServeMux(),
	}
	server.routes()
	return server
}

func (s *Server) routes() {
	s.mux.HandleFunc("POST /data", s.CreatePair)
	s.mux.HandleFunc("GET /data", s.GetPairs)
	s.mux.HandleFunc("GET /data/{key}", s.FindPair)
	s.mux.HandleFunc("DELETE /data/{key}", s.DeletePair)
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

func (s *Server) CreatePair(w http.ResponseWriter, r *http.Request) {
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

func (s *Server) GetPairs(w http.ResponseWriter, r *http.Request) {
	list := make([]model.Json, 0, len(s.store.GetAllPairs()))
	for k, v := range s.store.GetAllPairs() {
		list = append(list, model.Json{Key: k, Value: v})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(list)
}

func (s *Server) FindPair(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")

	v, ok := s.store.GetOnePair(key)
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

func (s *Server) DeletePair(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")

	ok := s.store.DeletePair(key)
	if !ok {
		http.Error(w, "Can't find pair", http.StatusNotFound)
		return
	}

	w.Header()
}
