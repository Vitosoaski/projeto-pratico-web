package api

import (
	"io/fs"
	"log"
	"net/http"
	"strings"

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
	mux.HandleFunc("POST /api/auth/login", s.login)
	mux.HandleFunc("POST /api/auth/logout", s.requireAuth(s.logout))
	mux.HandleFunc("GET /api/auth/me", s.requireAuth(s.me))

	mux.HandleFunc("GET /api/shows", s.listarShows)
	mux.HandleFunc("GET /api/shows/{id}", s.buscarShow)
	mux.HandleFunc("POST /api/shows", s.requireAdmin(s.criarShow))
	mux.HandleFunc("PUT /api/shows/{id}", s.requireAdmin(s.atualizarShow))
	mux.HandleFunc("DELETE /api/shows/{id}", s.requireAdmin(s.apagarShow))

	mux.HandleFunc("POST /api/shows/{id}/setores", s.requireAdmin(s.criarSetor))
	mux.HandleFunc("PATCH /api/setores/{id}", s.requireAdmin(s.atualizarSetor))
	mux.HandleFunc("DELETE /api/setores/{id}", s.requireAdmin(s.apagarSetor))

	mux.HandleFunc("GET /api/ingressos", s.requireAuth(s.listarIngressos))
	mux.HandleFunc("POST /api/ingressos", s.requireAuth(s.comprarIngresso))
	mux.HandleFunc("DELETE /api/ingressos/{id}", s.requireAuth(s.cancelarIngresso))

	web, err := fs.Sub(s.static, "web")
	if err != nil {
		log.Fatalf("pasta web não encontrada: %v", err)
	}
	arquivos := http.FileServer(http.FS(web))
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			writeError(w, http.StatusNotFound, "rota não encontrada")
			return
		}
		arquivos.ServeHTTP(w, r)
	})

	return logger(recoverer(mux))
}

func (s *Server) saude(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
