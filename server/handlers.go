package server

import (
	"fmt"
	"net/http"

	"github.com/sobczykm/goque/queue"
)

func (s *Server) getQueues(w http.ResponseWriter, r *http.Request) {
	fmt.Println("List of queues:")
	w.WriteHeader(200)
	queues := s.queues
	fmt.Fprintf(w, "List of queues %v", queues)

}
func (s *Server) addQueue(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	fmt.Println("Add queue", id)
	_, exists := s.queues[id]
	if exists == true {
		w.WriteHeader(409)
		w.Write([]byte("But this queue already existis........"))
		return
	}
	s.queues[id] = queue.New(id)
	w.WriteHeader(200)
	w.Write([]byte("List of queues:"))

}
