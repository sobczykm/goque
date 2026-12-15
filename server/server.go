package server

import (
	"net/http"

	"github.com/sobczykm/goque/queue"
)

type Server struct {
	queues map[string]*queue.Queue
	mux    *http.ServeMux
}

func New() *Server {
	s := &Server{
		queues: make(map[string]*queue.Queue),
		mux:    http.NewServeMux(),
	}

	s.routes()

	return s
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /queues", s.getQueues)
	s.mux.HandleFunc("GET /add/{id}", s.addQueue)
}

func (s *Server) Start(addr string) error {
	return http.ListenAndServe(addr, s.mux)
}
