package api

import (
	"context"
	"fmt"
	"net/http"
	"testing"
)

func TestApagarShow(t *testing.T) {
	ts, st := novoServidor(t)
	admin := logarAdmin(t, ts, st)
	id := criarShow(t, admin, ts.URL)
	url := fmt.Sprintf("%s/api/shows/%d", ts.URL, id)

	resp, corpo := req(t, admin, "DELETE", url, nil)
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("status = %d, esperado 204 (corpo = %v)", resp.StatusCode, corpo)
	}
	if corpo != nil {
		t.Errorf("204 não deve ter corpo: %v", corpo)
	}

	resp, _ = req(t, admin, "GET", url, nil)
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("depois de apagar: status = %d, esperado 404", resp.StatusCode)
	}
}

func TestApagarShowInexistente(t *testing.T) {
	ts, st := novoServidor(t)
	admin := logarAdmin(t, ts, st)

	resp, _ := req(t, admin, "DELETE", ts.URL+"/api/shows/9999", nil)
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("status = %d, esperado 404", resp.StatusCode)
	}

	resp, _ = req(t, admin, "DELETE", ts.URL+"/api/shows/abc", nil)
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("id inválido: status = %d, esperado 400", resp.StatusCode)
	}
}

func TestApagarShowSemPermissao(t *testing.T) {
	ts, st := novoServidor(t)
	id := criarShow(t, logarAdmin(t, ts, st), ts.URL)
	url := fmt.Sprintf("%s/api/shows/%d", ts.URL, id)

	resp, _ := req(t, novoCliente(t, ts), "DELETE", url, nil)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("sem login: status = %d, esperado 401", resp.StatusCode)
	}

	comum := novoCliente(t, ts)
	req(t, comum, "POST", ts.URL+"/api/auth/cadastro", cadastroValido())
	resp, _ = req(t, comum, "DELETE", url, nil)
	if resp.StatusCode != http.StatusForbidden {
		t.Errorf("usuário comum: status = %d, esperado 403", resp.StatusCode)
	}
}

func TestApagarShowComIngressos(t *testing.T) {
	ts, st := novoServidor(t)
	admin := logarAdmin(t, ts, st)
	id := criarShow(t, admin, ts.URL)

	// simula uma venda direto no banco (a rota de compra ainda não existe)
	ctx := context.Background()
	_, err := st.Pool().Exec(ctx, `
		INSERT INTO setores (show_id, nome, preco_centavos, capacidade, disponivel)
		VALUES ($1, 'Pista', 10000, 10, 9)`, id)
	if err != nil {
		t.Fatal(err)
	}
	_, err = st.Pool().Exec(ctx, `
		INSERT INTO ingressos (usuario_id, setor_id, quantidade)
		SELECT u.id, s.id, 1 FROM usuarios u, setores s LIMIT 1`)
	if err != nil {
		t.Fatal(err)
	}

	resp, corpo := req(t, admin, "DELETE", fmt.Sprintf("%s/api/shows/%d", ts.URL, id), nil)
	if resp.StatusCode != http.StatusConflict {
		t.Errorf("status = %d, esperado 409", resp.StatusCode)
	}
	if msg, _ := corpo["erro"].(string); msg == "" {
		t.Errorf("409 sem mensagem de erro: %v", corpo)
	}
}
