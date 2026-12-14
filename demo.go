package main

// Demo determinística: quatro azulejos de exemplo (URL, Wi-Fi, Pix e
// vCard) gerados de verdade pelo encoder, sempre com os mesmos números.

import (
	"fmt"
	"strings"
)

// ExemploDemo é um item da demo com o código já gerado.
type ExemploDemo struct {
	Tipo    string   `json:"tipo"`
	Rotulo  string   `json:"rotulo"`
	Payload string   `json:"payload"`
	Versao  int      `json:"versao"`
	Nivel   string   `json:"nivel"`
	Mascara int      `json:"mascara"`
	Tamanho int      `json:"tamanho"`
	Escuros int      `json:"escuros"`
	Penalid int      `json:"penalidade"`
	Matriz  []string `json:"matriz"`
}

// RelatorioDemo é a saída completa da demo (texto e JSON usam a mesma).
type RelatorioDemo struct {
	Agente   string        `json:"agente"`
	Exemplos []ExemploDemo `json:"exemplos"`
}

func pedidosDemo() []struct {
	rotulo string
	pedido Pedido
} {
	return []struct {
		rotulo string
		pedido Pedido
	}{
		{"URL da oficina", Pedido{Tipo: "texto", Nivel: "M", Texto: "https://exemplo.br/azulejo"}},
		{"Wi-Fi da casa (senha com ; e :)", Pedido{Tipo: "wifi", Nivel: "M",
			SSID: "Casa;Azul:5G", Senha: "azulejo;2026", Seguranca: "WPA"}},
		{"Pix de R$ 42,50", Pedido{Tipo: "pix", Nivel: "M",
			Chave: "123e4567-e89b-12d3-a456-426655440000", Nome: "Fulano de Tal",
			Cidade: "Brasília", Valor: 42.50, TxID: "AZULEJO475"}},
		{"Contato da ceramista", Pedido{Tipo: "vcard", Nivel: "M",
			Nome: "Maria do Carmo Silva", Telefone: "+55 11 98765-4321",
			Email: "maria@exemplo.br", Empresa: "Cerâmica Azul, Lda.",
			Cargo: "Mestra azulejista", Cidade: "São Paulo"}},
	}
}

// Demo gera os quatro exemplos e devolve o relatório.
func Demo() (*RelatorioDemo, error) {
	rel := &RelatorioDemo{Agente: "ARA 475 Azulejo"}
	for _, item := range pedidosDemo() {
		payload, err := MontarPayload(item.pedido)
		if err != nil {
			return nil, err
		}
		nivel, err := ParseNivel(item.pedido.Nivel)
		if err != nil {
			return nil, err
		}
		codigo, err := Gerar(payload, nivel, -1)
		if err != nil {
			return nil, err
		}
		rel.Exemplos = append(rel.Exemplos, ExemploDemo{
			Tipo: item.pedido.Tipo, Rotulo: item.rotulo, Payload: payload,
			Versao: codigo.Versao, Nivel: codigo.Nivel.String(),
			Mascara: codigo.Mascara, Tamanho: codigo.Tamanho,
			Escuros: codigo.Escuros, Penalid: codigo.Penalidade,
			Matriz: codigo.Matriz(),
		})
	}
	return rel, nil
}

// TextoDemo formata o relatório para o terminal, com o primeiro QR
// desenhado em blocos.
func TextoDemo(rel *RelatorioDemo) string {
	var sb strings.Builder
	sb.WriteString("ARA 475 Azulejo — demo embutida: quatro azulejos gerados na hora\n")
	sb.WriteString("encoder próprio (modo byte, Reed–Solomon GF(256), máscara por penalidade), 100% local\n\n")
	for i, ex := range rel.Exemplos {
		fmt.Fprintf(&sb, "%d. %s [%s]\n", i+1, ex.Rotulo, ex.Tipo)
		fmt.Fprintf(&sb, "   payload: %s\n", strings.ReplaceAll(ex.Payload, "\r\n", " ⏎ "))
		fmt.Fprintf(&sb, "   versão %d-%s · %d×%d módulos · máscara %d · penalidade %d · %d módulos escuros\n",
			ex.Versao, ex.Nivel, ex.Tamanho, ex.Tamanho, ex.Mascara, ex.Penalid, ex.Escuros)
	}
	primeiro := rel.Exemplos[0]
	codigo, err := Gerar(primeiro.Payload, NivelM, -1)
	if err == nil {
		fmt.Fprintf(&sb, "\no azulejo nº 1 (%s), em blocos:\n%s", primeiro.Payload, codigo.Texto())
	}
	sb.WriteString("\nrode ./bin/ara475 serve e monte o seu na parede de azulejos (127.0.0.1:4750)\n")
	return sb.String()
}
