package api

import (
	"io/fs"
	"log"
	"net/http"

	"ingressos/internal/store"
)

type Server struct {
	store  *store.Store
	static fs.FS
}

// static deve conter a pasta web/ na raiz.
func New(st *store.Store, static fs.FS) *Server {
	return &Server{store: st, static: static}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/saude", s.saude)
	mux.HandleFunc("POST /api/auth/cadastro", s.cadastro)

	web, err := fs.Sub(s.static, "web")
	if err != nil {
		log.Fatalf("pasta web não encontrada: %v", err)
	}
	mux.Handle("/", http.FileServer(http.FS(web)))

	return logger(recoverer(mux))
}

func (s *Server) saude(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
