package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func cadastroValido() map[string]any {
	return map[string]any{"nome": "Ana", "email": " Ana@X.com ", "senha": "12345678"}
}

func TestCadastro(t *testing.T) {
	ts, _ := novoServidor(t)
	resp, corpo := req(t, novoCliente(t, ts), "POST", ts.URL+"/api/auth/cadastro", cadastroValido())

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, corpo = %v", resp.StatusCode, corpo)
	}
	if corpo["email"] != "ana@x.com" {
		t.Errorf("email = %v, esperado normalizado", corpo["email"])
	}
	if corpo["papel"] != "usuario" {
		t.Errorf("papel = %v", corpo["papel"])
	}
	for _, campo := range []string{"senha", "senha_hash", "SenhaHash"} {
		if _, ok := corpo[campo]; ok {
			t.Errorf("resposta não deveria ter o campo %q", campo)
		}
	}
}

func TestCadastroValidacao(t *testing.T) {
	ts, _ := novoServidor(t)
	c := novoCliente(t, ts)

	casos := map[string]map[string]any{
		"nome curto":     {"nome": "A", "email": "a@x.com", "senha": "12345678"},
		"email inválido": {"nome": "Ana", "email": "nao-email", "senha": "12345678"},
		"senha curta":    {"nome": "Ana", "email": "a@x.com", "senha": "123"},
		"campo extra":    {"nome": "Ana", "email": "a@x.com", "senha": "12345678", "admin": true},
	}
	for nome, corpo := range casos {
		t.Run(nome, func(t *testing.T) {
			resp, r := req(t, c, "POST", ts.URL+"/api/auth/cadastro", corpo)
			if resp.StatusCode != http.StatusBadRequest {
				t.Fatalf("status = %d, esperado 400", resp.StatusCode)
			}
			if msg, _ := r["erro"].(string); msg == "" {
				t.Errorf("sem mensagem de erro: %v", r)
			}
		})
	}

	t.Run("json malformado", func(t *testing.T) {
		r, _ := http.NewRequest("POST", ts.URL+"/api/auth/cadastro", strings.NewReader("{"))
		r.Header.Set("Content-Type", "application/json")
		resp, err := c.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("status = %d, esperado 400", resp.StatusCode)
		}
	})
}

func TestCadastroSemContentType(t *testing.T) {
	ts, _ := novoServidor(t)
	body := `{"nome":"Ana","email":"a@x.com","senha":"12345678"}`
	resp, err := novoCliente(t, ts).Post(ts.URL+"/api/auth/cadastro", "text/plain", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnsupportedMediaType {
		t.Errorf("status = %d, esperado 415", resp.StatusCode)
	}
}

func TestCadastroEmailRepetido(t *testing.T) {
	ts, _ := novoServidor(t)
	c := novoCliente(t, ts)
	req(t, c, "POST", ts.URL+"/api/auth/cadastro", cadastroValido())

	resp, _ := req(t, c, "POST", ts.URL+"/api/auth/cadastro",
		map[string]any{"nome": "Outra Ana", "email": "ANA@x.com", "senha": "abcdefgh"})
	if resp.StatusCode != http.StatusConflict {
		t.Errorf("status = %d, esperado 409", resp.StatusCode)
	}
}

func TestSenhaComHash(t *testing.T) {
	ts, st := novoServidor(t)
	req(t, novoCliente(t, ts), "POST", ts.URL+"/api/auth/cadastro", cadastroValido())

	var hash string
	err := st.Pool().QueryRow(context.Background(),
		"SELECT senha_hash FROM usuarios WHERE email = 'ana@x.com'").Scan(&hash)
	if err != nil {
		t.Fatal(err)
	}
	if hash == "12345678" {
		t.Fatal("senha salva em texto puro")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte("12345678")); err != nil {
		t.Errorf("hash não confere com a senha: %v", err)
	}
}

func TestPanicVira500(t *testing.T) {
	h := recoverer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("algo deu muito errado")
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, esperado 500", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"erro"`) {
		t.Errorf("corpo = %s", rec.Body.String())
	}
}
