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

	writeJSON(w, http.StatusCreated, u)
}
