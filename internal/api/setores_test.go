package api

import (
	"context"
	"fmt"
	"net/http"
	"testing"
)

func setorValido() map[string]any {
	return map[string]any{"nome": "Pista", "preco_centavos": 15000, "capacidade": 10}
}

// criarSetor cria um setor no show e devolve o id.
func criarSetor(t *testing.T, c *http.Client, url string, showID int, setor map[string]any) int {
	t.Helper()
	resp, corpo := req(t, c, "POST", fmt.Sprintf("%s/api/shows/%d/setores", url, showID), setor)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("criando setor: status = %d, corpo = %v", resp.StatusCode, corpo)
	}
	return int(corpo["id"].(float64))
}

func TestCriarSetor(t *testing.T) {
	ts, st := novoServidor(t)
	admin := logarAdmin(t, ts, st)
	showID := criarShow(t, admin, ts.URL)

	resp, corpo := req(t, admin, "POST", fmt.Sprintf("%s/api/shows/%d/setores", ts.URL, showID), setorValido())
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, corpo = %v", resp.StatusCode, corpo)
	}
	if corpo["disponivel"] != float64(10) || corpo["show_id"] != float64(showID) {
		t.Errorf("corpo = %v", corpo)
	}

	_, show := req(t, novoCliente(t, ts), "GET", fmt.Sprintf("%s/api/shows/%d", ts.URL, showID), nil)
	if setores, _ := show["setores"].([]any); len(setores) != 1 {
		t.Errorf("show deveria listar 1 setor: %v", show["setores"])
	}
}

func TestCriarSetorErros(t *testing.T) {
	ts, st := novoServidor(t)
	admin := logarAdmin(t, ts, st)
	showID := criarShow(t, admin, ts.URL)
	url := fmt.Sprintf("%s/api/shows/%d/setores", ts.URL, showID)

	resp, _ := req(t, admin, "POST", ts.URL+"/api/shows/9999/setores", setorValido())
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("show inexistente: status = %d, esperado 404", resp.StatusCode)
	}

	casos := map[string]map[string]any{
		"capacidade zero": {"nome": "Pista", "preco_centavos": 100, "capacidade": 0},
		"preço negativo":  {"nome": "Pista", "preco_centavos": -1, "capacidade": 10},
		"sem nome":        {"nome": " ", "preco_centavos": 100, "capacidade": 10},
	}
	for nome, setor := range casos {
		t.Run(nome, func(t *testing.T) {
			resp, _ := req(t, admin, "POST", url, setor)
			if resp.StatusCode != http.StatusBadRequest {
				t.Errorf("status = %d, esperado 400", resp.StatusCode)
			}
		})
	}

	comum := novoCliente(t, ts)
	req(t, comum, "POST", ts.URL+"/api/auth/cadastro", cadastroValido())
	if resp, _ := req(t, comum, "POST", url, setorValido()); resp.StatusCode != http.StatusForbidden {
		t.Errorf("usuário comum: status = %d, esperado 403", resp.StatusCode)
	}
}

func TestPatchSetor(t *testing.T) {
	ts, st := novoServidor(t)
	admin := logarAdmin(t, ts, st)
	id := criarSetor(t, admin, ts.URL, criarShow(t, admin, ts.URL), setorValido())
	url := fmt.Sprintf("%s/api/setores/%d", ts.URL, id)

	resp, corpo := req(t, admin, "PATCH", url, map[string]any{"preco_centavos": 5000})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, corpo = %v", resp.StatusCode, corpo)
	}
	if corpo["preco_centavos"] != float64(5000) || corpo["nome"] != "Pista" || corpo["capacidade"] != float64(10) {
		t.Errorf("PATCH deveria mudar só o preço: %v", corpo)
	}

	if resp, _ := req(t, admin, "PATCH", url, map[string]any{}); resp.StatusCode != http.StatusBadRequest {
		t.Errorf("corpo vazio: status = %d, esperado 400", resp.StatusCode)
	}
	if resp, _ := req(t, admin, "PATCH", url, map[string]any{"nome": ""}); resp.StatusCode != http.StatusBadRequest {
		t.Errorf("nome vazio: status = %d, esperado 400", resp.StatusCode)
	}
	if resp, _ := req(t, admin, "PATCH", ts.URL+"/api/setores/9999", map[string]any{"nome": "VIP"}); resp.StatusCode != http.StatusNotFound {
		t.Errorf("inexistente: status = %d, esperado 404", resp.StatusCode)
	}
}

func TestPatchCapacidade(t *testing.T) {
	ts, st := novoServidor(t)
	admin := logarAdmin(t, ts, st)
	id := criarSetor(t, admin, ts.URL, criarShow(t, admin, ts.URL), setorValido())
	url := fmt.Sprintf("%s/api/setores/%d", ts.URL, id)

	// simula 3 ingressos vendidos de 10
	st.Pool().Exec(context.Background(), "UPDATE setores SET disponivel = 7 WHERE id = $1", id)

	resp, corpo := req(t, admin, "PATCH", url, map[string]any{"capacidade": 20})
	if resp.StatusCode != http.StatusOK || corpo["disponivel"] != float64(17) {
		t.Errorf("cap 20: status = %d, corpo = %v (esperado disponivel 17)", resp.StatusCode, corpo)
	}

	resp, _ = req(t, admin, "PATCH", url, map[string]any{"capacidade": 2})
	if resp.StatusCode != http.StatusConflict {
		t.Errorf("cap menor que vendidos: status = %d, esperado 409", resp.StatusCode)
	}

	resp, corpo = req(t, admin, "PATCH", url, map[string]any{"capacidade": 3})
	if resp.StatusCode != http.StatusOK || corpo["disponivel"] != float64(0) {
		t.Errorf("cap igual aos vendidos: status = %d, corpo = %v", resp.StatusCode, corpo)
	}
}

func TestApagarSetor(t *testing.T) {
	ts, st := novoServidor(t)
	admin := logarAdmin(t, ts, st)
	id := criarSetor(t, admin, ts.URL, criarShow(t, admin, ts.URL), setorValido())
	url := fmt.Sprintf("%s/api/setores/%d", ts.URL, id)

	if resp, _ := req(t, admin, "DELETE", url, nil); resp.StatusCode != http.StatusNoContent {
		t.Errorf("status = %d, esperado 204", resp.StatusCode)
	}
	if resp, _ := req(t, admin, "DELETE", url, nil); resp.StatusCode != http.StatusNotFound {
		t.Errorf("de novo: status = %d, esperado 404", resp.StatusCode)
	}
}

func TestApagarSetorComIngressos(t *testing.T) {
	ts, st := novoServidor(t)
	admin := logarAdmin(t, ts, st)
	id := criarSetor(t, admin, ts.URL, criarShow(t, admin, ts.URL), setorValido())

	_, err := st.Pool().Exec(context.Background(), `
		INSERT INTO ingressos (usuario_id, setor_id, quantidade)
		SELECT id, $1, 1 FROM usuarios LIMIT 1`, id)
	if err != nil {
		t.Fatal(err)
	}

	resp, _ := req(t, admin, "DELETE", fmt.Sprintf("%s/api/setores/%d", ts.URL, id), nil)
	if resp.StatusCode != http.StatusConflict {
		t.Errorf("status = %d, esperado 409", resp.StatusCode)
	}
}
