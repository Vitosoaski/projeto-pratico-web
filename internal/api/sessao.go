package api

import (
	"context"
	"errors"
	"net/http"
	"time"

	"ingressos/internal/store"
)

const (
	nomeCookie    = "sessao"
	duracaoSessao = 7 * 24 * time.Hour
)

// iniciarSessao cria a sessão no banco e envia o cookie com o id dela.
func (s *Server) iniciarSessao(w http.ResponseWriter, r *http.Request, usuarioID int64) error {
	id, expira, err := s.store.CriarSessao(r.Context(), usuarioID, duracaoSessao)
	if err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{
		Name:     nomeCookie,
		Value:    id,
		Path:     "/",
		Expires:  expira,
		HttpOnly: true,                 // JavaScript não consegue ler
		Secure:   true,                 // só trafega em HTTPS
		SameSite: http.SameSiteLaxMode, // não é enviado em POST vindo de outro site
	})
	return nil
}

type chaveUsuario struct{}

// usuarioDe devolve o usuário logado, colocado no contexto pelo requireAuth.
func usuarioDe(r *http.Request) store.Usuario {
	u, _ := r.Context().Value(chaveUsuario{}).(store.Usuario)
	return u
}

// requireAuth só deixa a requisição passar se houver uma sessão válida.
func (s *Server) requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(nomeCookie)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "login necessário")
			return
		}

		u, err := s.store.UsuarioPorSessao(r.Context(), c.Value)
		if errors.Is(err, store.ErrNaoEncontrado) {
			writeError(w, http.StatusUnauthorized, "sessão expirada, faça login novamente")
			return
		}
		if err != nil {
			erroInterno(w, r, err)
			return
		}

		ctx := context.WithValue(r.Context(), chaveUsuario{}, u)
		next(w, r.WithContext(ctx))
	}
}

// requireAdmin exige login e papel de administrador.
func (s *Server) requireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return s.requireAuth(func(w http.ResponseWriter, r *http.Request) {
		if usuarioDe(r).Papel != "admin" {
			writeError(w, http.StatusForbidden, "acesso restrito a administradores")
			return
		}
		next(w, r)
	})
}
