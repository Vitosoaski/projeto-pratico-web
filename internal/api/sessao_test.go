package api

import (
	"net/http"
	"testing"
)

func TestMe(t *testing.T) {
	ts, _ := novoServidor(t)
	c := novoCliente(t, ts)
	req(t, c, "POST", ts.URL+"/api/auth/cadastro", cadastroValido())

	resp, corpo := req(t, c, "GET", ts.URL+"/api/auth/me", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, esperado 200", resp.StatusCode)
	}
	if corpo["email"] != "ana@x.com" || corpo["nome"] != "Ana" {
		t.Errorf("corpo = %v", corpo)
	}
}

func TestMeSemLogin(t *testing.T) {
	ts, _ := novoServidor(t)

	resp, _ := req(t, novoCliente(t, ts), "GET", ts.URL+"/api/auth/me", nil)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("status = %d, esperado 401", resp.StatusCode)
	}
}

func TestLogout(t *testing.T) {
	ts, _ := novoServidor(t)
	c := novoCliente(t, ts)
	req(t, c, "POST", ts.URL+"/api/auth/cadastro", cadastroValido())

	resp, corpo := req(t, c, "POST", ts.URL+"/api/auth/logout", nil)
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("status = %d, esperado 204", resp.StatusCode)
	}
	if corpo != nil {
		t.Errorf("204 não deve ter corpo: %v", corpo)
	}
	if c := cookieSessao(resp); c == nil || c.MaxAge >= 0 {
		t.Errorf("logout deveria mandar o cookie expirado (MaxAge < 0): %+v", c)
	}

	resp, _ = req(t, c, "GET", ts.URL+"/api/auth/me", nil)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("depois do logout: status = %d, esperado 401", resp.StatusCode)
	}
}

func TestLogoutApagaSessaoNoBanco(t *testing.T) {
	ts, st := novoServidor(t)
	c := novoCliente(t, ts)
	resp, _ := req(t, c, "POST", ts.URL+"/api/auth/cadastro", cadastroValido())
	cookieAntigo := cookieSessao(resp)

	req(t, c, "POST", ts.URL+"/api/auth/logout", nil)

	// mesmo guardando o cookie antigo, a sessão não pode mais valer
	if _, err := st.UsuarioPorSessao(t.Context(), cookieAntigo.Value); err == nil {
		t.Error("a sessão continua no banco depois do logout")
	}
}
