package api

import (
	"log"
	"net/http"
	"runtime/debug"
	"time"
)

// recoverer transforma um panic em resposta 500 em vez de derrubar a conexão.
func recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if p := recover(); p != nil {
				log.Printf("panic em %s %s: %v\n%s", r.Method, r.URL.Path, p, debug.Stack())
				writeError(w, http.StatusInternalServerError, "erro interno")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// statusWriter guarda o status enviado para poder registrar no log.
type statusWriter struct {
	http.ResponseWriter
	status int
}

func (sw *statusWriter) WriteHeader(code int) {
	sw.status = code
	sw.ResponseWriter.WriteHeader(code)
}

func logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inicio := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(sw, r)
		log.Printf("%s %s %d %s", r.Method, r.URL.Path, sw.status, time.Since(inicio).Round(time.Millisecond))
	})
}

// erroInterno registra o erro real no log e devolve só uma mensagem genérica.
func erroInterno(w http.ResponseWriter, r *http.Request, err error) {
	log.Printf("erro em %s %s: %v", r.Method, r.URL.Path, err)
	writeError(w, http.StatusInternalServerError, "erro interno")
}
