package api

import (
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"ingressos/internal/store"
)

const capacidadeMaxima = 100000

func validarNomeSetor(nome string) string {
	if nome == "" {
		return "o nome do setor é obrigatório"
	}
	if utf8.RuneCountInString(nome) > 100 {
		return "o nome do setor deve ter no máximo 100 caracteres"
	}
	return ""
}

func validarPreco(preco int) string {
	if preco < 0 {
		return "o preço não pode ser negativo"
	}
	return ""
}

func validarCapacidade(capacidade int) string {
	if capacidade <= 0 || capacidade > capacidadeMaxima {
		return "a capacidade deve ser entre 1 e 100000"
	}
	return ""
}

type setorReq struct {
	Nome          string `json:"nome"`
	PrecoCentavos int    `json:"preco_centavos"`
	Capacidade    int    `json:"capacidade"`
}

func (s *Server) criarSetor(w http.ResponseWriter, r *http.Request) {
	showID, ok := pathID(w, r)
	if !ok {
		return
	}
	var b setorReq
	if !decodeJSON(w, r, &b) {
		return
	}
	b.Nome = strings.TrimSpace(b.Nome)

	for _, msg := range []string{validarNomeSetor(b.Nome), validarPreco(b.PrecoCentavos), validarCapacidade(b.Capacidade)} {
		if msg != "" {
			writeError(w, http.StatusBadRequest, msg)
			return
		}
	}

	se, err := s.store.CriarSetor(r.Context(), showID, store.Setor{
		Nome: b.Nome, PrecoCentavos: b.PrecoCentavos, Capacidade: b.Capacidade,
	})
	if errors.Is(err, store.ErrNaoEncontrado) {
		writeError(w, http.StatusNotFound, "show não encontrado")
		return
	}
	if err != nil {
		erroInterno(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, se)
}

// atualizarSetor altera só os campos enviados (PATCH).
func (s *Server) atualizarSetor(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var p store.SetorPatch
	if !decodeJSON(w, r, &p) {
		return
	}
	if p.Nome == nil && p.PrecoCentavos == nil && p.Capacidade == nil {
		writeError(w, http.StatusBadRequest, "envie ao menos um campo: nome, preco_centavos ou capacidade")
		return
	}

	var msg string
	if p.Nome != nil {
		nome := strings.TrimSpace(*p.Nome)
		p.Nome = &nome
		msg = validarNomeSetor(nome)
	}
	if msg == "" && p.PrecoCentavos != nil {
		msg = validarPreco(*p.PrecoCentavos)
	}
	if msg == "" && p.Capacidade != nil {
		msg = validarCapacidade(*p.Capacidade)
	}
	if msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}

	se, err := s.store.AtualizarSetor(r.Context(), id, p)
	switch {
	case errors.Is(err, store.ErrNaoEncontrado):
		writeError(w, http.StatusNotFound, "setor não encontrado")
	case errors.Is(err, store.ErrCapacidadeInsuficiente):
		writeError(w, http.StatusConflict, "a capacidade não pode ser menor que os ingressos já vendidos")
	case err != nil:
		erroInterno(w, r, err)
	default:
		writeJSON(w, http.StatusOK, se)
	}
}

func (s *Server) apagarSetor(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}

	err := s.store.ApagarSetor(r.Context(), id)
	switch {
	case errors.Is(err, store.ErrNaoEncontrado):
		writeError(w, http.StatusNotFound, "setor não encontrado")
	case errors.Is(err, store.ErrTemIngressos):
		writeError(w, http.StatusConflict, "não é possível apagar: o setor já tem ingressos vendidos")
	case err != nil:
		erroInterno(w, r, err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}
