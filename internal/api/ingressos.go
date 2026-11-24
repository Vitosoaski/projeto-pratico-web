package api

import (
	"errors"
	"net/http"

	"ingressos/internal/store"
)

type compraReq struct {
	SetorID    int64 `json:"setor_id"`
	Quantidade int   `json:"quantidade"`
}

func (s *Server) listarIngressos(w http.ResponseWriter, r *http.Request) {
	lista, err := s.store.ListarIngressos(r.Context(), usuarioDe(r).ID)
	if err != nil {
		erroInterno(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, lista)
}

func (s *Server) comprarIngresso(w http.ResponseWriter, r *http.Request) {
	var b compraReq
	if !decodeJSON(w, r, &b) {
		return
	}
	if b.SetorID <= 0 {
		writeError(w, http.StatusBadRequest, "informe o setor_id")
		return
	}
	if b.Quantidade < 1 || b.Quantidade > 4 {
		writeError(w, http.StatusBadRequest, "a quantidade deve ser de 1 a 4 ingressos")
		return
	}

	ing, err := s.store.ComprarIngresso(r.Context(), usuarioDe(r).ID, b.SetorID, b.Quantidade)
	switch {
	case errors.Is(err, store.ErrNaoEncontrado):
		writeError(w, http.StatusNotFound, "setor não encontrado")
	case errors.Is(err, store.ErrEsgotado), errors.Is(err, store.ErrShowPassado):
		writeError(w, http.StatusConflict, err.Error())
	case err != nil:
		erroInterno(w, r, err)
	default:
		writeJSON(w, http.StatusCreated, ing)
	}
}

func (s *Server) cancelarIngresso(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}

	err := s.store.CancelarIngresso(r.Context(), usuarioDe(r).ID, id)
	switch {
	case errors.Is(err, store.ErrNaoEncontrado):
		// mesmo se o ingresso for de outra pessoa: não revelamos que ele existe
		writeError(w, http.StatusNotFound, "ingresso não encontrado")
	case err != nil:
		erroInterno(w, r, err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}
