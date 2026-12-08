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
		"senha longa":    {"nome": "Ana", "email": "a@x.com", "senha": strings.Repeat("a", 73)},
		"email longo":    {"nome": "Ana", "email": strings.Repeat("a", 250) + "@x.com", "senha": "12345678"},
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

func cookieSessao(resp *http.Response) *http.Cookie {
	for _, c := range resp.Cookies() {
		if c.Name == "sessao" {
			return c
		}
	}
	return nil
}

func TestCadastroJaLoga(t *testing.T) {
	ts, _ := novoServidor(t)
	resp, _ := req(t, novoCliente(t, ts), "POST", ts.URL+"/api/auth/cadastro", cadastroValido())

	c := cookieSessao(resp)
	if c == nil {
		t.Fatal("cadastro não criou cookie de sessão")
	}
	if !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteLaxMode {
		t.Errorf("cookie sem as flags de segurança: %+v", c)
	}
}

func TestLogin(t *testing.T) {
	ts, _ := novoServidor(t)
	req(t, novoCliente(t, ts), "POST", ts.URL+"/api/auth/cadastro", cadastroValido())

	// outro "navegador", sem o cookie do cadastro
	resp, corpo := req(t, novoCliente(t, ts), "POST", ts.URL+"/api/auth/login",
		map[string]any{"email": "ANA@x.com", "senha": "12345678"})

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, corpo = %v", resp.StatusCode, corpo)
	}
	if corpo["email"] != "ana@x.com" {
		t.Errorf("corpo = %v", corpo)
	}
	if cookieSessao(resp) == nil {
		t.Error("login não criou cookie de sessão")
	}
}

func TestLoginInvalido(t *testing.T) {
	ts, _ := novoServidor(t)
	c := novoCliente(t, ts)
	req(t, c, "POST", ts.URL+"/api/auth/cadastro", cadastroValido())

	casos := map[string]map[string]any{
		"senha errada":      {"email": "ana@x.com", "senha": "senhaerrada"},
		"email inexistente": {"email": "ninguem@x.com", "senha": "12345678"},
	}
	for nome, corpo := range casos {
		t.Run(nome, func(t *testing.T) {
			resp, r := req(t, novoCliente(t, ts), "POST", ts.URL+"/api/auth/login", corpo)
			if resp.StatusCode != http.StatusUnauthorized {
				t.Fatalf("status = %d, esperado 401", resp.StatusCode)
			}
			// mesma mensagem nos dois casos para não revelar quais e-mails existem
			if r["erro"] != "e-mail ou senha inválidos" {
				t.Errorf("erro = %v", r["erro"])
			}
		})
	}

	invalidos := map[string]map[string]any{
		"sem senha":   {"email": "ana@x.com"},
		"email longo": {"email": strings.Repeat("a", 250) + "@x.com", "senha": "12345678"},
		"senha longa": {"email": "ana@x.com", "senha": strings.Repeat("a", 73)},
	}
	for nome, corpo := range invalidos {
		t.Run(nome, func(t *testing.T) {
			resp, r := req(t, novoCliente(t, ts), "POST", ts.URL+"/api/auth/login", corpo)
			if resp.StatusCode != http.StatusBadRequest {
				t.Fatalf("status = %d, esperado 400", resp.StatusCode)
			}
			if msg, _ := r["erro"].(string); msg == "" {
				t.Errorf("sem mensagem de erro: %v", r)
			}
		})
	}
}

func TestRequireAuth(t *testing.T) {
	ts, st := novoServidor(t)
	s := New(st, estaticosTeste())
	h := s.requireAuth(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"nome": usuarioDe(r).Nome})
	})

	resp, _ := req(t, novoCliente(t, ts), "POST", ts.URL+"/api/auth/cadastro", cadastroValido())
	cookie := cookieSessao(resp)

	chamar := func(c *http.Cookie) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", "/", nil)
		if c != nil {
			r.AddCookie(c)
		}
		rec := httptest.NewRecorder()
		h(rec, r)
		return rec
	}

	if rec := chamar(nil); rec.Code != http.StatusUnauthorized {
		t.Errorf("sem cookie: status = %d, esperado 401", rec.Code)
	}
	if rec := chamar(&http.Cookie{Name: "sessao", Value: "inventada"}); rec.Code != http.StatusUnauthorized {
		t.Errorf("sessão inventada: status = %d, esperado 401", rec.Code)
	}
	rec := chamar(cookie)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Ana") {
		t.Errorf("sessão válida: status = %d, corpo = %s", rec.Code, rec.Body.String())
	}

	st.Pool().Exec(context.Background(), "UPDATE sessoes SET expira_em = now() - interval '1 minute'")
	if rec := chamar(cookie); rec.Code != http.StatusUnauthorized {
		t.Errorf("sessão expirada: status = %d, esperado 401", rec.Code)
	}
}

func TestRequireAdmin(t *testing.T) {
	ts, st := novoServidor(t)
	s := New(st, estaticosTeste())
	h := s.requireAdmin(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	resp, _ := req(t, novoCliente(t, ts), "POST", ts.URL+"/api/auth/cadastro", cadastroValido())
	cookie := cookieSessao(resp)

	chamar := func() int {
		r := httptest.NewRequest("GET", "/", nil)
		r.AddCookie(cookie)
		rec := httptest.NewRecorder()
		h(rec, r)
		return rec.Code
	}

	if code := chamar(); code != http.StatusForbidden {
		t.Errorf("usuário comum: status = %d, esperado 403", code)
	}
	st.Pool().Exec(context.Background(), "UPDATE usuarios SET papel = 'admin'")
	if code := chamar(); code != http.StatusNoContent {
		t.Errorf("admin: status = %d, esperado 204", code)
	}
}
