package api

import (
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"ingressos/internal/store"
)

// showReq é o corpo aceito no POST e no PUT de shows.
// data_hora chega como texto para podermos dar uma mensagem de erro clara.
type showReq struct {
	Titulo    string `json:"titulo"`
	Artista   string `json:"artista"`
	Local     string `json:"local"`
	Descricao string `json:"descricao"`
	DataHora  string `json:"data_hora"`
}

// validar confere os campos e converte para store.Show.
// Retorna uma mensagem de erro, ou "" se estiver tudo certo.
func (b showReq) validar(exigirFuturo bool) (store.Show, string) {
	sh := store.Show{
		Titulo:    strings.TrimSpace(b.Titulo),
		Artista:   strings.TrimSpace(b.Artista),
		Local:     strings.TrimSpace(b.Local),
		Descricao: strings.TrimSpace(b.Descricao),
	}

	obrigatorios := []struct{ nome, valor string }{
		{"titulo", sh.Titulo}, {"artista", sh.Artista}, {"local", sh.Local},
	}
	for _, c := range obrigatorios {
		if c.valor == "" {
			return sh, "o campo " + c.nome + " é obrigatório"
		}
		if utf8.RuneCountInString(c.valor) > 200 {
			return sh, "o campo " + c.nome + " deve ter no máximo 200 caracteres"
		}
	}
	if utf8.RuneCountInString(sh.Descricao) > 2000 {
		return sh, "a descrição deve ter no máximo 2000 caracteres"
	}

	dataHora, err := time.Parse(time.RFC3339, b.DataHora)
	if err != nil {
		return sh, "data_hora inválida, use o formato 2026-12-31T20:00:00-03:00"
	}
	if exigirFuturo && !dataHora.After(time.Now()) {
		return sh, "a data do show precisa ser no futuro"
	}
	sh.DataHora = dataHora

	return sh, ""
}

func (s *Server) listarShows(w http.ResponseWriter, r *http.Request) {
	shows, err := s.store.ListarShows(r.Context())
	if err != nil {
		erroInterno(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, shows)
}

func (s *Server) buscarShow(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}

	sh, err := s.store.BuscarShow(r.Context(), id)
	if errors.Is(err, store.ErrNaoEncontrado) {
		writeError(w, http.StatusNotFound, "show não encontrado")
		return
	}
	if err != nil {
		erroInterno(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, sh)
}

func (s *Server) criarShow(w http.ResponseWriter, r *http.Request) {
	var b showReq
	if !decodeJSON(w, r, &b) {
		return
	}
	sh, msg := b.validar(true)
	if msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}

	sh, err := s.store.CriarShow(r.Context(), sh)
	if err != nil {
		erroInterno(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, sh)
}

func (s *Server) atualizarShow(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var b showReq
	if !decodeJSON(w, r, &b) {
		return
	}
	// na edição a data pode ficar no passado (ex.: corrigir um show que já ocorreu)
	sh, msg := b.validar(false)
	if msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}
	sh.ID = id

	sh, err := s.store.AtualizarShow(r.Context(), sh)
	if errors.Is(err, store.ErrNaoEncontrado) {
		writeError(w, http.StatusNotFound, "show não encontrado")
		return
	}
	if err != nil {
		erroInterno(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, sh)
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
