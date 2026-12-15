package main

import (
	"fmt"
	"log"
	"net/http"
)

type Queue struct {
	name         string
	pendingTasks int
}
type Server struct {
	queues map[string]Queue
}

func main() {
	fmt.Println("this is a go queue")
	mux := http.NewServeMux()
	s := Server{queues: make(map[string]Queue)}
	mux.HandleFunc("GET /queues", s.getQueues)
	mux.HandleFunc("GET /add/{id}", s.addQueue)
	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		log.Fatal("Damn it's gone...")
	}
}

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
	s.queues[id] = Queue{name: id}
	w.WriteHeader(200)
	w.Write([]byte("List of queues:"))

}
