package api

import (
	"fmt"
	"net/http"
	"testing"
	"time"
)

func showValido() map[string]any {
	return map[string]any{
		"titulo":    "Noite do Rock",
		"artista":   "Banda X",
		"local":     "Arena Central",
		"descricao": "Abertura às 19h",
		"data_hora": time.Now().Add(30 * 24 * time.Hour).Format(time.RFC3339),
	}
}

// criarShow cria um show pelo admin e devolve o id.
func criarShow(t *testing.T, c *http.Client, url string) int {
	t.Helper()
	resp, corpo := req(t, c, "POST", url+"/api/shows", showValido())
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("criando show: status = %d, corpo = %v", resp.StatusCode, corpo)
	}
	return int(corpo["id"].(float64))
}

func TestCriarShowAdmin(t *testing.T) {
	ts, st := novoServidor(t)
	admin := logarAdmin(t, ts, st)

	resp, corpo := req(t, admin, "POST", ts.URL+"/api/shows", showValido())
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, corpo = %v", resp.StatusCode, corpo)
	}
	if corpo["id"] == nil || corpo["titulo"] != "Noite do Rock" {
		t.Errorf("corpo = %v", corpo)
	}
	if setores, ok := corpo["setores"].([]any); !ok || len(setores) != 0 {
		t.Errorf("setores deveria ser lista vazia: %v", corpo["setores"])
	}

	// leitura é pública: um visitante sem login vê o show
	resp, lista := reqLista(t, novoCliente(t, ts), "GET", ts.URL+"/api/shows", nil)
	if resp.StatusCode != http.StatusOK || len(lista) != 1 {
		t.Errorf("listagem: status = %d, itens = %d", resp.StatusCode, len(lista))
	}
}

func TestListarShowsVazio(t *testing.T) {
	ts, _ := novoServidor(t)
	resp, dados := fazerReq(t, novoCliente(t, ts), "GET", ts.URL+"/api/shows", nil)
	if resp.StatusCode != http.StatusOK || string(dados) != "[]" {
		t.Errorf("status = %d, corpo = %s (esperado [])", resp.StatusCode, dados)
	}
}

func TestCriarShowSemPermissao(t *testing.T) {
	ts, _ := novoServidor(t)

	resp, _ := req(t, novoCliente(t, ts), "POST", ts.URL+"/api/shows", showValido())
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("sem login: status = %d, esperado 401", resp.StatusCode)
	}

	comum := novoCliente(t, ts)
	req(t, comum, "POST", ts.URL+"/api/auth/cadastro", cadastroValido())
	resp, _ = req(t, comum, "POST", ts.URL+"/api/shows", showValido())
	if resp.StatusCode != http.StatusForbidden {
		t.Errorf("usuário comum: status = %d, esperado 403", resp.StatusCode)
	}
}

func TestCriarShowValidacao(t *testing.T) {
	ts, st := novoServidor(t)
	admin := logarAdmin(t, ts, st)

	casos := map[string]func(m map[string]any){
		"titulo vazio":    func(m map[string]any) { m["titulo"] = "   " },
		"sem artista":     func(m map[string]any) { delete(m, "artista") },
		"data inválida":   func(m map[string]any) { m["data_hora"] = "ontem" },
		"data no passado": func(m map[string]any) { m["data_hora"] = "2020-01-01T20:00:00-03:00" },
	}
	for nome, alterar := range casos {
		t.Run(nome, func(t *testing.T) {
			show := showValido()
			alterar(show)
			resp, corpo := req(t, admin, "POST", ts.URL+"/api/shows", show)
			if resp.StatusCode != http.StatusBadRequest {
				t.Errorf("status = %d, esperado 400 (corpo = %v)", resp.StatusCode, corpo)
			}
		})
	}
}

func TestBuscarShow(t *testing.T) {
	ts, st := novoServidor(t)
	id := criarShow(t, logarAdmin(t, ts, st), ts.URL)
	visitante := novoCliente(t, ts)

	resp, corpo := req(t, visitante, "GET", fmt.Sprintf("%s/api/shows/%d", ts.URL, id), nil)
	if resp.StatusCode != http.StatusOK || corpo["artista"] != "Banda X" {
		t.Errorf("status = %d, corpo = %v", resp.StatusCode, corpo)
	}

	resp, _ = req(t, visitante, "GET", ts.URL+"/api/shows/9999", nil)
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("inexistente: status = %d, esperado 404", resp.StatusCode)
	}

	resp, _ = req(t, visitante, "GET", ts.URL+"/api/shows/abc", nil)
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("id inválido: status = %d, esperado 400", resp.StatusCode)
	}
}

func TestAtualizarShow(t *testing.T) {
	ts, st := novoServidor(t)
	admin := logarAdmin(t, ts, st)
	id := criarShow(t, admin, ts.URL)

	novo := showValido()
	novo["titulo"] = "Noite do Rock - Edição Extra"
	resp, corpo := req(t, admin, "PUT", fmt.Sprintf("%s/api/shows/%d", ts.URL, id), novo)
	if resp.StatusCode != http.StatusOK || corpo["titulo"] != "Noite do Rock - Edição Extra" {
		t.Errorf("status = %d, corpo = %v", resp.StatusCode, corpo)
	}

	resp, _ = req(t, admin, "PUT", ts.URL+"/api/shows/9999", novo)
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("inexistente: status = %d, esperado 404", resp.StatusCode)
	}
}
