package api

import (
	"errors"
	"fmt"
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

const (
	maxEmail = 254 // maior e-mail válido pela RFC 5321
	minSenha = 8
	maxSenha = 72 // o bcrypt só usa os primeiros 72 bytes da senha
)

func normalizarEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func validarCadastro(c cadastroReq) string {
	if n := utf8.RuneCountInString(c.Nome); n < 2 || n > 100 {
		return "o nome deve ter entre 2 e 100 caracteres"
	}
	if len(c.Email) > maxEmail {
		return fmt.Sprintf("o e-mail deve ter no máximo %d caracteres", maxEmail)
	}
	addr, err := mail.ParseAddress(c.Email)
	if err != nil || addr.Address != c.Email {
		return "e-mail inválido"
	}
	if len(c.Senha) < minSenha {
		return fmt.Sprintf("a senha deve ter pelo menos %d caracteres", minSenha)
	}
	if len(c.Senha) > maxSenha {
		return fmt.Sprintf("a senha deve ter no máximo %d caracteres", maxSenha)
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
	if len(l.Email) > maxEmail || len(l.Senha) > maxSenha {
		writeError(w, http.StatusBadRequest, "e-mail ou senha longos demais")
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
		writeError(w, http.StatusUnauthorized, "login necessário")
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
