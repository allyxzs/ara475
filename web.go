package main

// Servidor web só em 127.0.0.1:4750 e API JSON (200/400/404/405).

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

const portaPadrao = 4750

// Resposta é o JSON de um QR gerado.
type Resposta struct {
	Payload     string   `json:"payload"`
	Versao      int      `json:"versao"`
	Nivel       string   `json:"nivel"`
	Mascara     int      `json:"mascara"`
	Tamanho     int      `json:"tamanho"`
	Escuros     int      `json:"escuros"`
	Penalidade  int      `json:"penalidade"`
	Penalidades [8]int   `json:"penalidades"`
	Capacidade  int      `json:"capacidadeBytes"`
	Bytes       int      `json:"bytesPayload"`
	Matriz      []string `json:"matriz"`
	SVG         string   `json:"svg"`
}

func respostaDe(c *Codigo) Resposta {
	return Resposta{
		Payload: c.Payload, Versao: c.Versao, Nivel: c.Nivel.String(),
		Mascara: c.Mascara, Tamanho: c.Tamanho, Escuros: c.Escuros,
		Penalidade: c.Penalidade, Penalidades: c.Penalidades,
		Capacidade: c.Capacidade, Bytes: len([]byte(c.Payload)),
		Matriz: c.Matriz(), SVG: c.SVG(),
	}
}

func cmdServe(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	porta := fs.Int("porta", portaPadrao, "")
	if err := fs.Parse(args); err != nil {
		return err
	}
	endereco := fmt.Sprintf("127.0.0.1:%d", *porta)
	fmt.Printf("ARA 475 Azulejo — parede de azulejos em http://%s (só nesta máquina; Ctrl+C para sair)\n", endereco)
	return http.ListenAndServe(endereco, novoServidor())
}

func novoServidor() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", paginaInicial)
	mux.HandleFunc("/api/saude", apiSaude)
	mux.HandleFunc("/api/demo", apiDemo)
	mux.HandleFunc("/api/gerar", apiGerar)
	mux.HandleFunc("/api/qr.svg", apiArquivoQR)
	mux.HandleFunc("/api/qr.png", apiArquivoQR)
	return mux
}

func escreverJSON(w http.ResponseWriter, status int, valor any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(valor)
}

func erroJSON(w http.ResponseWriter, status int, mensagem string) {
	escreverJSON(w, status, map[string]any{"erro": mensagem})
}

func metodoErrado(w http.ResponseWriter, permitido string) {
	w.Header().Set("Allow", permitido)
	erroJSON(w, http.StatusMethodNotAllowed, "método não permitido aqui (use "+permitido+")")
}

func paginaInicial(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		erroJSON(w, http.StatusNotFound, "rota desconhecida: "+r.URL.Path)
		return
	}
	if r.Method != http.MethodGet {
		metodoErrado(w, "GET")
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(paginaHTML))
}

func apiSaude(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		metodoErrado(w, "GET")
		return
	}
	escreverJSON(w, http.StatusOK, map[string]any{
		"ok": true, "agente": "ARA 475 Azulejo", "porta": portaPadrao,
	})
}

func apiDemo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		metodoErrado(w, "GET")
		return
	}
	rel, err := Demo()
	if err != nil {
		erroJSON(w, http.StatusInternalServerError, err.Error())
		return
	}
	escreverJSON(w, http.StatusOK, rel)
}

func gerarDePedido(p Pedido) (*Codigo, error) {
	payload, err := MontarPayload(p)
	if err != nil {
		return nil, err
	}
	nivelTexto := p.Nivel
	if strings.TrimSpace(nivelTexto) == "" {
		nivelTexto = "M"
	}
	nivel, err := ParseNivel(nivelTexto)
	if err != nil {
		return nil, err
	}
	return Gerar(payload, nivel, -1)
}

func apiGerar(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		metodoErrado(w, "POST")
		return
	}
	var p Pedido
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
	if err := dec.Decode(&p); err != nil {
		erroJSON(w, http.StatusBadRequest, "JSON inválido: "+err.Error())
		return
	}
	codigo, err := gerarDePedido(p)
	if err != nil {
		erroJSON(w, http.StatusBadRequest, err.Error())
		return
	}
	escreverJSON(w, http.StatusOK, respostaDe(codigo))
}

// apiArquivoQR serve o QR pronto em SVG ou PNG a partir de ?texto=&nivel=
// (o payload já montado, para o botão de baixar da página).
func apiArquivoQR(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		metodoErrado(w, "GET")
		return
	}
	texto := r.URL.Query().Get("texto")
	if texto == "" {
		erroJSON(w, http.StatusBadRequest, "falta o parâmetro texto")
		return
	}
	nivelTexto := r.URL.Query().Get("nivel")
	if nivelTexto == "" {
		nivelTexto = "M"
	}
	nivel, err := ParseNivel(nivelTexto)
	if err != nil {
		erroJSON(w, http.StatusBadRequest, err.Error())
		return
	}
	codigo, err := Gerar(texto, nivel, -1)
	if err != nil {
		erroJSON(w, http.StatusBadRequest, err.Error())
		return
	}
	if strings.HasSuffix(r.URL.Path, ".svg") {
		w.Header().Set("Content-Type", "image/svg+xml; charset=utf-8")
		w.Header().Set("Content-Disposition", `attachment; filename="ara475-qr.svg"`)
		_, _ = w.Write([]byte(codigo.SVG()))
		return
	}
	escala := 10
	if v := r.URL.Query().Get("escala"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			erroJSON(w, http.StatusBadRequest, "escala inválida: "+v)
			return
		}
		escala = n
	}
	png, err := codigo.PNG(escala)
	if err != nil {
		erroJSON(w, http.StatusBadRequest, err.Error())
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Content-Disposition", `attachment; filename="ara475-qr.png"`)
	_, _ = w.Write(png)
}
