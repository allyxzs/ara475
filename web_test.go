package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func pedir(t *testing.T, metodo, caminho, corpo string) (int, []byte, http.Header) {
	t.Helper()
	var leitor io.Reader
	if corpo != "" {
		leitor = strings.NewReader(corpo)
	}
	req := httptest.NewRequest(metodo, caminho, leitor)
	rec := httptest.NewRecorder()
	novoServidor().ServeHTTP(rec, req)
	return rec.Code, rec.Body.Bytes(), rec.Header()
}

func TestWebPaginaESaude(t *testing.T) {
	status, corpo, _ := pedir(t, "GET", "/", "")
	if status != 200 || !strings.Contains(string(corpo), "ARA") ||
		!strings.Contains(string(corpo), "Azulejo") ||
		!strings.Contains(string(corpo), "Assentar azulejo") {
		t.Errorf("página: status %d", status)
	}
	// offline: nada de CDN ou fonte externa
	for _, proibido := range []string{"http://cdn", "https://cdn", "fonts.googleapis", "unpkg", "jsdelivr"} {
		if strings.Contains(string(corpo), proibido) {
			t.Errorf("página referencia recurso externo %q", proibido)
		}
	}
	status, corpo, _ = pedir(t, "GET", "/api/saude", "")
	var saude map[string]any
	if status != 200 || json.Unmarshal(corpo, &saude) != nil ||
		saude["ok"] != true || saude["porta"] != float64(4750) {
		t.Errorf("saúde: %d %s", status, corpo)
	}
}

func TestWebDemoEGerar(t *testing.T) {
	status, corpo, _ := pedir(t, "GET", "/api/demo", "")
	var rel RelatorioDemo
	if status != 200 || json.Unmarshal(corpo, &rel) != nil || len(rel.Exemplos) != 4 {
		t.Fatalf("demo web: %d %s", status, corpo)
	}
	status, corpo, _ = pedir(t, "POST", "/api/gerar",
		`{"tipo":"pix","chave":"maria@exemplo.br","nome":"Maria","cidade":"São Paulo","valor":10}`)
	var resp Resposta
	if status != 200 || json.Unmarshal(corpo, &resp) != nil {
		t.Fatalf("gerar pix: %d %s", status, corpo)
	}
	if !strings.HasPrefix(resp.Payload, "000201") || resp.Versao < 1 ||
		len(resp.Matriz) != resp.Tamanho || !strings.HasPrefix(resp.SVG, "<svg ") {
		t.Errorf("resposta do Pix inesperada: %+v", resp)
	}
}

func TestWebErros(t *testing.T) {
	casos := []struct {
		metodo, caminho, corpo string
		status                 int
	}{
		{"GET", "/api/gerar", "", 405},
		{"POST", "/api/saude", "", 405},
		{"POST", "/", "", 405},
		{"GET", "/nao-existe", "", 404},
		{"POST", "/api/gerar", "{quebrado", 400},
		{"POST", "/api/gerar", `{"tipo":"wifi"}`, 400},
		{"POST", "/api/gerar", `{"tipo":"texto","texto":"x","nivel":"Z"}`, 400},
		{"GET", "/api/qr.svg", "", 400},
		{"GET", "/api/qr.png?texto=x&escala=abc", "", 400},
		{"POST", "/api/qr.svg?texto=x", "", 405},
	}
	for _, caso := range casos {
		status, corpo, _ := pedir(t, caso.metodo, caso.caminho, caso.corpo)
		if status != caso.status {
			t.Errorf("%s %s: status %d, esperado %d (%s)", caso.metodo, caso.caminho, status, caso.status, corpo)
		}
		var erro map[string]any
		if json.Unmarshal(corpo, &erro) != nil || erro["erro"] == nil {
			t.Errorf("%s %s: corpo de erro sem campo erro: %s", caso.metodo, caso.caminho, corpo)
		}
	}
}

func TestWebArquivosQR(t *testing.T) {
	status, corpo, cab := pedir(t, "GET", "/api/qr.svg?texto=HELLO%20WORLD&nivel=Q", "")
	if status != 200 || !strings.HasPrefix(string(corpo), "<svg ") ||
		!strings.Contains(cab.Get("Content-Type"), "image/svg+xml") {
		t.Errorf("qr.svg: %d %s", status, cab.Get("Content-Type"))
	}
	status, corpo, cab = pedir(t, "GET", "/api/qr.png?texto=HELLO%20WORLD&nivel=Q&escala=4", "")
	if status != 200 || len(corpo) < 8 || string(corpo[1:4]) != "PNG" ||
		cab.Get("Content-Type") != "image/png" {
		t.Errorf("qr.png: %d %s", status, cab.Get("Content-Type"))
	}
}
