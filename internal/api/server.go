package api

import (
	"io/fs"
	"log"
	"net/http"
)

type Server struct {
	static fs.FS
}

// static deve conter a pasta web/ na raiz.
func New(static fs.FS) *Server {
	return &Server{static: static}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/saude", s.saude)

	web, err := fs.Sub(s.static, "web")
	if err != nil {
		log.Fatalf("pasta web não encontrada: %v", err)
	}
	mux.Handle("/", http.FileServer(http.FS(web)))

	return mux
}

func (s *Server) saude(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
