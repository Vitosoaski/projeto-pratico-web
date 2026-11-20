package api

import (
	"errors"
	"net/http"
	"net/mail"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"

	"ingressos/internal/store"
)

type cadastroReq struct {
	Nome  string `json:"nome"`
	Email string `json:"email"`
	Senha string `json:"senha"`
}

func normalizarEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func validarCadastro(c cadastroReq) string {
	if n := utf8.RuneCountInString(c.Nome); n < 2 || n > 100 {
		return "o nome deve ter entre 2 e 100 caracteres"
	}
	addr, err := mail.ParseAddress(c.Email)
	if err != nil || addr.Address != c.Email {
		return "e-mail inválido"
	}
	if len(c.Senha) < 8 {
		return "a senha deve ter pelo menos 8 caracteres"
	}
	if len(c.Senha) > 72 {
		return "a senha deve ter no máximo 72 caracteres"
	}
	return ""
}

func (s *Server) cadastro(w http.ResponseWriter, r *http.Request) {
	var c cadastroReq
	if !decodeJSON(w, r, &c) {
		return
	}
	c.Nome = strings.TrimSpace(c.Nome)
	c.Email = normalizarEmail(c.Email)

	if msg := validarCadastro(c); msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(c.Senha), bcrypt.DefaultCost)
	if err != nil {
		erroInterno(w, r, err)
		return
	}

	u, err := s.store.CriarUsuario(r.Context(), c.Nome, c.Email, string(hash))
	if errors.Is(err, store.ErrEmailEmUso) {
		writeError(w, http.StatusConflict, "este e-mail já está cadastrado")
		return
	}
	if err != nil {
		erroInterno(w, r, err)
		return
	}

	// já entra logado depois de criar a conta
	if err := s.iniciarSessao(w, r, u.ID); err != nil {
		erroInterno(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, u)
}

type loginReq struct {
	Email string `json:"email"`
	Senha string `json:"senha"`
}

// hash usado quando o e-mail não existe, para o login demorar o mesmo tempo
// e não dar pista de quais e-mails estão cadastrados.
var hashFalso, _ = bcrypt.GenerateFromPassword([]byte("senha-que-ninguem-usa"), bcrypt.DefaultCost)

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var l loginReq
	if !decodeJSON(w, r, &l) {
		return
	}
	l.Email = normalizarEmail(l.Email)
	if l.Email == "" || l.Senha == "" {
		writeError(w, http.StatusBadRequest, "informe e-mail e senha")
		return
	}

	u, err := s.store.UsuarioPorEmail(r.Context(), l.Email)
	if errors.Is(err, store.ErrNaoEncontrado) {
		bcrypt.CompareHashAndPassword(hashFalso, []byte(l.Senha))
		writeError(w, http.StatusUnauthorized, "e-mail ou senha inválidos")
		return
	}
	if err != nil {
		erroInterno(w, r, err)
		return
	}

	if bcrypt.CompareHashAndPassword([]byte(u.SenhaHash), []byte(l.Senha)) != nil {
		writeError(w, http.StatusUnauthorized, "e-mail ou senha inválidos")
		return
	}

	if err := s.iniciarSessao(w, r, u.ID); err != nil {
		erroInterno(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, u)
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, usuarioDe(r))
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	c, err := r.Cookie(nomeCookie)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "login nescessário")
		return
	}

	if err := s.store.ApagarSessao(r.Context(), c.Value); err != nil {
		erroInterno(w, r, err)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     nomeCookie,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	})

	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) apagarShow(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}

	err := s.store.ApagarShow(r.Context(), id)
	switch {
	case errors.Is(err, store.ErrNaoEncontrado):
		writeError(w, http.StatusNotFound, "show não encontrado")
	case errors.Is(err, store.ErrTemIngressos):
		writeError(w, http.StatusConflict, "não é possível apagar: o show já tem ingressos vendidos")
	case err != nil:
		erroInterno(w, r, err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}
