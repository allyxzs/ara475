package main

// Montadores de payload: texto/URL, Wi-Fi, Pix copia-e-cola (EMV com
// CRC16-CCITT) e contato vCard 3.0. Tudo local, sem rede.

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

// Pedido reúne os campos de todos os tipos de payload.
type Pedido struct {
	Tipo      string  `json:"tipo"`
	Nivel     string  `json:"nivel"`
	Texto     string  `json:"texto"`
	SSID      string  `json:"ssid"`
	Senha     string  `json:"senha"`
	Seguranca string  `json:"seguranca"` // WPA, WEP ou nopass
	Oculta    bool    `json:"oculta"`
	Chave     string  `json:"chave"` // Pix
	Nome      string  `json:"nome"`
	Cidade    string  `json:"cidade"`
	Valor     float64 `json:"valor"`
	TxID      string  `json:"txid"`
	Descricao string  `json:"descricao"`
	Telefone  string  `json:"telefone"`
	Email     string  `json:"email"`
	Empresa   string  `json:"empresa"`
	Cargo     string  `json:"cargo"`
	URL       string  `json:"url"`
}

// MontarPayload valida o pedido e devolve a string exata que vai no QR.
func MontarPayload(p Pedido) (string, error) {
	switch strings.ToLower(strings.TrimSpace(p.Tipo)) {
	case "", "texto", "url":
		texto := strings.TrimSpace(p.Texto)
		if texto == "" {
			return "", fmt.Errorf("texto vazio: escreva o texto ou a URL do QR")
		}
		return texto, nil
	case "wifi":
		return payloadWiFi(p)
	case "pix":
		return payloadPix(p)
	case "vcard", "contato":
		return payloadVCard(p)
	}
	return "", fmt.Errorf("tipo desconhecido %q (use texto, wifi, pix ou vcard)", p.Tipo)
}

// escaparWiFi protege os separadores do formato WIFI: com barra invertida.
func escaparWiFi(s string) string {
	var sb strings.Builder
	for _, r := range s {
		if strings.ContainsRune(`\;,: "`, r) && r != ' ' {
			sb.WriteByte('\\')
		}
		sb.WriteRune(r)
	}
	return sb.String()
}

func payloadWiFi(p Pedido) (string, error) {
	ssid := p.SSID
	if strings.TrimSpace(ssid) == "" {
		return "", fmt.Errorf("Wi-Fi sem SSID: informe o nome da rede")
	}
	seg := strings.ToUpper(strings.TrimSpace(p.Seguranca))
	if seg == "" {
		seg = "WPA"
	}
	if seg != "WPA" && seg != "WEP" && seg != "NOPASS" {
		return "", fmt.Errorf("segurança Wi-Fi inválida %q (use WPA, WEP ou nopass)", p.Seguranca)
	}
	if seg == "NOPASS" {
		seg = "nopass"
	}
	var sb strings.Builder
	sb.WriteString("WIFI:T:" + seg + ";S:" + escaparWiFi(ssid) + ";")
	if seg != "nopass" {
		if p.Senha == "" {
			return "", fmt.Errorf("rede %s sem senha: informe a senha ou use nopass", seg)
		}
		sb.WriteString("P:" + escaparWiFi(p.Senha) + ";")
	}
	if p.Oculta {
		sb.WriteString("H:true;")
	}
	sb.WriteString(";")
	return sb.String(), nil
}

// CRC16CCITT é o CRC-16/CCITT-FALSE (polinômio 0x1021, inicial 0xFFFF)
// que fecha o Pix copia-e-cola. Valor de conferência: "123456789" → 0x29B1.
func CRC16CCITT(dados string) uint16 {
	crc := uint16(0xFFFF)
	for i := 0; i < len(dados); i++ {
		crc ^= uint16(dados[i]) << 8
		for j := 0; j < 8; j++ {
			if crc&0x8000 != 0 {
				crc = crc<<1 ^ 0x1021
			} else {
				crc <<= 1
			}
		}
	}
	return crc
}

func campoEMV(id, valor string) string {
	return fmt.Sprintf("%s%02d%s", id, len(valor), valor)
}

// normalizarPix tira acentos, sobe para maiúsculas e corta no limite
// do manual do Pix (nome ≤ 25, cidade ≤ 15).
func normalizarPix(s string, limite int) string {
	acentos := map[rune]rune{
		'á': 'a', 'à': 'a', 'â': 'a', 'ã': 'a', 'ä': 'a',
		'é': 'e', 'è': 'e', 'ê': 'e', 'ë': 'e',
		'í': 'i', 'ì': 'i', 'î': 'i', 'ï': 'i',
		'ó': 'o', 'ò': 'o', 'ô': 'o', 'õ': 'o', 'ö': 'o',
		'ú': 'u', 'ù': 'u', 'û': 'u', 'ü': 'u',
		'ç': 'c', 'ñ': 'n',
	}
	var sb strings.Builder
	for _, r := range strings.TrimSpace(s) {
		r = unicode.ToLower(r)
		if base, ok := acentos[r]; ok {
			r = base
		}
		if r < 128 && (unicode.IsLetter(r) || unicode.IsDigit(r) || r == ' ') {
			sb.WriteRune(unicode.ToUpper(r))
		}
	}
	out := strings.Join(strings.Fields(sb.String()), " ")
	if len(out) > limite {
		out = strings.TrimSpace(out[:limite])
	}
	return out
}

func payloadPix(p Pedido) (string, error) {
	chave := strings.TrimSpace(p.Chave)
	if chave == "" {
		return "", fmt.Errorf("Pix sem chave: informe a chave (CPF, e-mail, telefone ou aleatória)")
	}
	if len(chave) > 77 {
		return "", fmt.Errorf("chave Pix longa demais (%d caracteres; o campo 26 comporta até 77)", len(chave))
	}
	nome := normalizarPix(p.Nome, 25)
	if nome == "" {
		return "", fmt.Errorf("Pix sem nome do recebedor")
	}
	cidade := normalizarPix(p.Cidade, 15)
	if cidade == "" {
		return "", fmt.Errorf("Pix sem cidade do recebedor")
	}
	if p.Valor < 0 {
		return "", fmt.Errorf("valor do Pix negativo (%.2f)", p.Valor)
	}
	txid := strings.TrimSpace(p.TxID)
	if txid == "" {
		txid = "***"
	}
	if txid != "***" {
		if len(txid) > 25 {
			return "", fmt.Errorf("txid longo demais (%d caracteres; máximo 25)", len(txid))
		}
		for _, r := range txid {
			if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
				return "", fmt.Errorf("txid %q inválido: só letras e números (ou *** para nenhum)", txid)
			}
		}
	}
	conta := campoEMV("00", "BR.GOV.BCB.PIX") + campoEMV("01", chave)
	if desc := strings.TrimSpace(p.Descricao); desc != "" {
		if len(conta)+4+len(desc) > 99 {
			return "", fmt.Errorf("descrição do Pix longa demais para o campo 26 (máx. 99 no total)")
		}
		conta += campoEMV("02", desc)
	}
	var sb strings.Builder
	sb.WriteString(campoEMV("00", "01"))   // formato do payload
	sb.WriteString(campoEMV("26", conta))  // conta Pix
	sb.WriteString(campoEMV("52", "0000")) // categoria
	sb.WriteString(campoEMV("53", "986"))  // moeda: real
	if p.Valor > 0 {
		sb.WriteString(campoEMV("54", strconv.FormatFloat(p.Valor, 'f', 2, 64)))
	}
	sb.WriteString(campoEMV("58", "BR"))
	sb.WriteString(campoEMV("59", nome))
	sb.WriteString(campoEMV("60", cidade))
	sb.WriteString(campoEMV("62", campoEMV("05", txid)))
	sb.WriteString("6304")
	return sb.String() + fmt.Sprintf("%04X", CRC16CCITT(sb.String())), nil
}

// escaparVCard protege vírgula, ponto-e-vírgula, barra e quebra de linha.
func escaparVCard(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, "\r\n", `\n`)
	s = strings.ReplaceAll(s, "\n", `\n`)
	s = strings.ReplaceAll(s, ",", `\,`)
	s = strings.ReplaceAll(s, ";", `\;`)
	return s
}

// dobrarLinha quebra linhas do vCard em até 75 octetos (continuação
// começa com um espaço), sem partir um caractere UTF-8.
func dobrarLinha(linha string) string {
	if len(linha) <= 75 {
		return linha
	}
	var partes []string
	restante := linha
	limite := 75
	for len(restante) > limite {
		corte := limite
		for corte > 0 && restante[corte]&0xC0 == 0x80 {
			corte--
		}
		partes = append(partes, restante[:corte])
		restante = restante[corte:]
		limite = 74 // o espaço da continuação conta
	}
	partes = append(partes, restante)
	return strings.Join(partes, "\r\n ")
}

func payloadVCard(p Pedido) (string, error) {
	nome := strings.TrimSpace(p.Nome)
	if nome == "" {
		return "", fmt.Errorf("vCard sem nome: informe o nome do contato")
	}
	if email := strings.TrimSpace(p.Email); email != "" && !strings.Contains(email, "@") {
		return "", fmt.Errorf("e-mail do vCard inválido %q (falta o @)", email)
	}
	partes := strings.Fields(nome)
	sobrenome := ""
	primeiro := nome
	if len(partes) > 1 {
		sobrenome = partes[len(partes)-1]
		primeiro = strings.Join(partes[:len(partes)-1], " ")
	}
	linhas := []string{
		"BEGIN:VCARD",
		"VERSION:3.0",
		"N:" + escaparVCard(sobrenome) + ";" + escaparVCard(primeiro) + ";;;",
		"FN:" + escaparVCard(nome),
	}
	if v := strings.TrimSpace(p.Empresa); v != "" {
		linhas = append(linhas, "ORG:"+escaparVCard(v))
	}
	if v := strings.TrimSpace(p.Cargo); v != "" {
		linhas = append(linhas, "TITLE:"+escaparVCard(v))
	}
	if v := strings.TrimSpace(p.Telefone); v != "" {
		linhas = append(linhas, "TEL;TYPE=CELL:"+escaparVCard(v))
	}
	if v := strings.TrimSpace(p.Email); v != "" {
		linhas = append(linhas, "EMAIL:"+escaparVCard(v))
	}
	if v := strings.TrimSpace(p.URL); v != "" {
		linhas = append(linhas, "URL:"+escaparVCard(v))
	}
	if v := strings.TrimSpace(p.Cidade); v != "" {
		linhas = append(linhas, "ADR:;;;"+escaparVCard(v)+";;;BR")
	}
	linhas = append(linhas, "END:VCARD")
	for i := range linhas {
		linhas[i] = dobrarLinha(linhas[i])
	}
	return strings.Join(linhas, "\r\n") + "\r\n", nil
}
