package api

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"

	"ingressos/internal/store"
)

// cenarioCompra cria show + setor com a capacidade dada e um usuário comum logado.
func cenarioCompra(t *testing.T, capacidade int) (url string, st *store.Store, cliente *http.Client, setorID int) {
	t.Helper()
	ts, st := novoServidor(t)
	admin := logarAdmin(t, ts, st)
	showID := criarShow(t, admin, ts.URL)
	setorID = criarSetor(t, admin, ts.URL, showID,
		map[string]any{"nome": "Pista", "preco_centavos": 10000, "capacidade": capacidade})

	cliente = novoCliente(t, ts)
	req(t, cliente, "POST", ts.URL+"/api/auth/cadastro", cadastroValido())
	return ts.URL, st, cliente, setorID
}

func disponivel(t *testing.T, st *store.Store, setorID int) int {
	t.Helper()
	var d int
	err := st.Pool().QueryRow(context.Background(),
		"SELECT disponivel FROM setores WHERE id = $1", setorID).Scan(&d)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func comprar(t *testing.T, c *http.Client, url string, setorID, qtd int) (*http.Response, map[string]any) {
	t.Helper()
	return req(t, c, "POST", url+"/api/ingressos", map[string]any{"setor_id": setorID, "quantidade": qtd})
}

func TestComprar(t *testing.T) {
	url, st, c, setorID := cenarioCompra(t, 5)

	resp, corpo := comprar(t, c, url, setorID, 2)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, corpo = %v", resp.StatusCode, corpo)
	}
	if corpo["quantidade"] != float64(2) || corpo["show_titulo"] != "Noite do Rock" {
		t.Errorf("corpo = %v", corpo)
	}
	if d := disponivel(t, st, setorID); d != 3 {
		t.Errorf("disponivel = %d, esperado 3", d)
	}

	resp, lista := reqLista(t, c, "GET", url+"/api/ingressos", nil)
	if resp.StatusCode != http.StatusOK || len(lista) != 1 || lista[0]["setor_nome"] != "Pista" {
		t.Errorf("meus ingressos: status = %d, lista = %v", resp.StatusCode, lista)
	}
}

func TestComprarMaisQueDisponivel(t *testing.T) {
	url, st, c, setorID := cenarioCompra(t, 3)

	resp, corpo := comprar(t, c, url, setorID, 4)
	if resp.StatusCode != http.StatusConflict {
		t.Errorf("status = %d, esperado 409 (corpo = %v)", resp.StatusCode, corpo)
	}
	if d := disponivel(t, st, setorID); d != 3 {
		t.Errorf("disponivel = %d, deveria continuar 3", d)
	}

	comprar(t, c, url, setorID, 3)
	resp, corpo = comprar(t, c, url, setorID, 1)
	if resp.StatusCode != http.StatusConflict || !strings.Contains(fmt.Sprint(corpo["erro"]), "esgotad") {
		t.Errorf("esgotado: status = %d, corpo = %v", resp.StatusCode, corpo)
	}
}

func TestComprarValidacao(t *testing.T) {
	url, _, c, setorID := cenarioCompra(t, 10)

	for _, qtd := range []int{0, 5} {
		if resp, _ := comprar(t, c, url, setorID, qtd); resp.StatusCode != http.StatusBadRequest {
			t.Errorf("quantidade %d: status = %d, esperado 400", qtd, resp.StatusCode)
		}
	}
	if resp, _ := comprar(t, c, url, 9999, 1); resp.StatusCode != http.StatusNotFound {
		t.Errorf("setor inexistente: status = %d, esperado 404", resp.StatusCode)
	}

	semLogin := &http.Client{Transport: c.Transport}
	if resp, _ := comprar(t, semLogin, url, setorID, 1); resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("sem login: status = %d, esperado 401", resp.StatusCode)
	}
	if resp, _ := fazerReq(t, semLogin, "GET", url+"/api/ingressos", nil); resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("listar sem login: status = %d, esperado 401", resp.StatusCode)
	}
}

func TestComprarShowPassado(t *testing.T) {
	url, st, c, setorID := cenarioCompra(t, 10)
	st.Pool().Exec(context.Background(), "UPDATE shows SET data_hora = now() - interval '1 day'")

	resp, corpo := comprar(t, c, url, setorID, 1)
	if resp.StatusCode != http.StatusConflict {
		t.Errorf("status = %d, esperado 409 (corpo = %v)", resp.StatusCode, corpo)
	}
	if d := disponivel(t, st, setorID); d != 10 {
		t.Errorf("disponivel = %d, deveria continuar 10", d)
	}
}

func TestCancelar(t *testing.T) {
	url, st, c, setorID := cenarioCompra(t, 5)
	_, corpo := comprar(t, c, url, setorID, 2)
	id := int(corpo["id"].(float64))
	urlIngresso := fmt.Sprintf("%s/api/ingressos/%d", url, id)

	// outro usuário não pode cancelar (e nem descobrir que o ingresso existe)
	intruso := &http.Client{Transport: c.Transport, Jar: novoJar(t)}
	req(t, intruso, "POST", url+"/api/auth/cadastro",
		map[string]any{"nome": "Beto", "email": "beto@x.com", "senha": "12345678"})
	if resp, _ := req(t, intruso, "DELETE", urlIngresso, nil); resp.StatusCode != http.StatusNotFound {
		t.Errorf("cancelar ingresso alheio: status = %d, esperado 404", resp.StatusCode)
	}
	if d := disponivel(t, st, setorID); d != 3 {
		t.Errorf("disponivel = %d, esperado 3 (ingresso não deveria ter sido cancelado)", d)
	}

	if resp, _ := req(t, c, "DELETE", urlIngresso, nil); resp.StatusCode != http.StatusNoContent {
		t.Errorf("status = %d, esperado 204", resp.StatusCode)
	}
	if d := disponivel(t, st, setorID); d != 5 {
		t.Errorf("disponivel = %d, esperado 5 após cancelar", d)
	}
	if resp, _ := req(t, c, "DELETE", urlIngresso, nil); resp.StatusCode != http.StatusNotFound {
		t.Errorf("cancelar de novo: status = %d, esperado 404", resp.StatusCode)
	}
}

// TestComprasConcorrentes dispara 50 compras ao mesmo tempo num setor com 10 lugares.
func TestComprasConcorrentes(t *testing.T) {
	const capacidade, compradores = 10, 50
	url, st, base, setorID := cenarioCompra(t, capacidade)

	clientes := make([]*http.Client, compradores)
	for i := range clientes {
		clientes[i] = &http.Client{Transport: base.Transport, Jar: novoJar(t)}
		req(t, clientes[i], "POST", url+"/api/auth/cadastro", map[string]any{
			"nome": "Fã", "email": fmt.Sprintf("fa%d@x.com", i), "senha": "12345678",
		})
	}

	var (
		wg      sync.WaitGroup
		mu      sync.Mutex
		status  = map[int]int{}
		largada = make(chan struct{})
	)
	for _, c := range clientes {
		wg.Add(1)
		go func(c *http.Client) {
			defer wg.Done()
			<-largada // todos esperam aqui e saem juntos
			resp, err := c.Post(url+"/api/ingressos", "application/json",
				strings.NewReader(fmt.Sprintf(`{"setor_id":%d,"quantidade":1}`, setorID)))
			if err != nil {
				t.Error(err)
				return
			}
			resp.Body.Close()
			mu.Lock()
			status[resp.StatusCode]++
			mu.Unlock()
		}(c)
	}
	close(largada)
	wg.Wait()

	if status[http.StatusCreated] != capacidade || status[http.StatusConflict] != compradores-capacidade {
		t.Errorf("respostas = %v, esperado %d×201 e %d×409", status, capacidade, compradores-capacidade)
	}
	if d := disponivel(t, st, setorID); d != 0 {
		t.Errorf("disponivel = %d, esperado 0", d)
	}
	var vendidos int
	st.Pool().QueryRow(context.Background(),
		"SELECT coalesce(sum(quantidade), 0) FROM ingressos WHERE setor_id = $1", setorID).Scan(&vendidos)
	if vendidos != capacidade {
		t.Errorf("ingressos vendidos = %d, esperado %d", vendidos, capacidade)
	}
}
