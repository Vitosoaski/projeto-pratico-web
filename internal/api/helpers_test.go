package api

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/joho/godotenv"

	"ingressos/internal/store"
)

// novoServidor recria as tabelas no banco de teste e sobe um servidor HTTPS
// (o cookie de sessão é Secure, então o cliente só o envia via HTTPS).
func novoServidor(t *testing.T) (*httptest.Server, *store.Store) {
	t.Helper()

	_ = godotenv.Load("../../.env")
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL não definida")
	}

	ctx := context.Background()
	st, err := store.Open(ctx, url)
	if err != nil {
		t.Fatalf("conectando ao banco: %v", err)
	}
	t.Cleanup(st.Close)

	schema, err := os.ReadFile("../../db/01-schema.sql")
	if err != nil {
		t.Fatal(err)
	}
	_, err = st.Pool().Exec(ctx, "DROP SCHEMA public CASCADE; CREATE SCHEMA public;")
	if err != nil {
		t.Fatalf("limpando banco: %v", err)
	}
	if _, err := st.Pool().Exec(ctx, string(schema)); err != nil {
		t.Fatalf("criando tabelas: %v", err)
	}

	ts := httptest.NewTLSServer(New(st, estaticosTeste()).Routes())
	t.Cleanup(ts.Close)
	return ts, st
}

// novoCliente devolve um cliente com seu próprio pote de cookies,
// como se fosse um navegador diferente.
func novoCliente(t *testing.T, ts *httptest.Server) *http.Client {
	t.Helper()
	// ts.Client() devolve sempre o mesmo objeto; criamos um novo com o mesmo transporte TLS
	return &http.Client{Transport: ts.Client().Transport, Jar: novoJar(t)}
}

func novoJar(t *testing.T) http.CookieJar {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	return jar
}

// fazerReq envia corpo como JSON e devolve a resposta e o corpo bruto.
func fazerReq(t *testing.T, c *http.Client, metodo, url string, corpo any) (*http.Response, []byte) {
	t.Helper()

	var body io.Reader
	if corpo != nil {
		b, err := json.Marshal(corpo)
		if err != nil {
			t.Fatal(err)
		}
		body = bytes.NewReader(b)
	}

	r, err := http.NewRequest(metodo, url, body)
	if err != nil {
		t.Fatal(err)
	}
	if corpo != nil {
		r.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	dados, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp, bytes.TrimSpace(dados)
}

// req é para respostas que são um objeto JSON (nil se vier vazia).
func req(t *testing.T, c *http.Client, metodo, url string, corpo any) (*http.Response, map[string]any) {
	t.Helper()
	resp, dados := fazerReq(t, c, metodo, url, corpo)
	if len(dados) == 0 {
		return resp, nil
	}
	var m map[string]any
	if err := json.Unmarshal(dados, &m); err != nil {
		t.Fatalf("resposta não é um objeto JSON: %s", dados)
	}
	return resp, m
}

// reqLista é para respostas que são uma lista JSON.
func reqLista(t *testing.T, c *http.Client, metodo, url string, corpo any) (*http.Response, []map[string]any) {
	t.Helper()
	resp, dados := fazerReq(t, c, metodo, url, corpo)
	var l []map[string]any
	if err := json.Unmarshal(dados, &l); err != nil {
		t.Fatalf("resposta não é uma lista JSON: %s", dados)
	}
	return resp, l
}

// logarAdmin cria uma conta, promove a admin e devolve o cliente já logado.
func logarAdmin(t *testing.T, ts *httptest.Server, st *store.Store) *http.Client {
	t.Helper()
	c := novoCliente(t, ts)
	req(t, c, "POST", ts.URL+"/api/auth/cadastro",
		map[string]any{"nome": "Admin", "email": "admin@x.com", "senha": "12345678"})
	_, err := st.Pool().Exec(context.Background(), "UPDATE usuarios SET papel = 'admin' WHERE email = 'admin@x.com'")
	if err != nil {
		t.Fatal(err)
	}
	return c
}
