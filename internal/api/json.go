package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"net/http"
	"strconv"
	"strings"
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("erro ao escrever resposta: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"erro": msg})
}

// decodeJSON lê o corpo da requisição em dst. Em caso de problema já
// responde com o erro adequado e retorna false.
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	tipo, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if tipo != "application/json" {
		writeError(w, http.StatusUnsupportedMediaType, "envie o corpo como application/json")
		return false
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 1 MB
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(dst); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido: "+mensagemJSON(err))
		return false
	}
	if dec.More() {
		writeError(w, http.StatusBadRequest, "JSON inválido: envie apenas um objeto")
		return false
	}
	return true
}

func mensagemJSON(err error) string {
	var tipoErrado *json.UnmarshalTypeError
	switch {
	case errors.As(err, &tipoErrado):
		return fmt.Sprintf("o campo %q tem tipo errado", tipoErrado.Field)
	case strings.HasPrefix(err.Error(), "json: unknown field "):
		return "campo desconhecido " + strings.TrimPrefix(err.Error(), "json: unknown field ")
	case errors.Is(err, io.EOF):
		return "corpo vazio"
	default:
		return "formato incorreto"
	}
}

// pathID lê o {id} da rota. Se não for um número positivo responde 400 e retorna false.
func pathID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "id inválido")
		return 0, false
	}
	return id, true
}
