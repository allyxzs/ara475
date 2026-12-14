package main

import (
	"fmt"
	"strings"
	"testing"
)

func TestCRC16ValorDeConferencia(t *testing.T) {
	// valor de conferência do CRC-16/CCITT-FALSE
	if got := CRC16CCITT("123456789"); got != 0x29B1 {
		t.Errorf("CRC16(123456789) = %04X, esperado 29B1", got)
	}
	if got := CRC16CCITT(""); got != 0xFFFF {
		t.Errorf("CRC16(vazio) = %04X, esperado FFFF", got)
	}
}

func TestWiFiEscape(t *testing.T) {
	payload, err := MontarPayload(Pedido{Tipo: "wifi", SSID: `Casa;Azul:5G, "fundos"`,
		Senha: `a\b;c:d,e"f`, Seguranca: "WPA", Oculta: true})
	if err != nil {
		t.Fatal(err)
	}
	esperado := `WIFI:T:WPA;S:Casa\;Azul\:5G\, \"fundos\";P:a\\b\;c\:d\,e\"f;H:true;;`
	if payload != esperado {
		t.Errorf("wifi:\n obtido   %s\n esperado %s", payload, esperado)
	}
}

func TestWiFiSemSenhaEErros(t *testing.T) {
	payload, err := MontarPayload(Pedido{Tipo: "wifi", SSID: "Praca", Seguranca: "nopass"})
	if err != nil || payload != "WIFI:T:nopass;S:Praca;;" {
		t.Errorf("nopass: %q %v", payload, err)
	}
	for _, p := range []Pedido{
		{Tipo: "wifi", Senha: "x"},                                  // sem SSID
		{Tipo: "wifi", SSID: "Rede"},                                // WPA sem senha
		{Tipo: "wifi", SSID: "Rede", Senha: "x", Seguranca: "WPA3"}, // segurança inválida
	} {
		if _, err := MontarPayload(p); err == nil {
			t.Errorf("wifi %+v deveria falhar", p)
		}
	}
}

// parseEMV lê os campos ID+tamanho+valor de um payload Pix.
func parseEMV(t *testing.T, s string) map[string]string {
	t.Helper()
	campos := map[string]string{}
	for len(s) > 0 {
		if len(s) < 4 {
			t.Fatalf("resto EMV curto: %q", s)
		}
		var tamanho int
		if _, err := fmt.Sscanf(s[2:4], "%02d", &tamanho); err != nil {
			t.Fatalf("tamanho EMV inválido em %q", s)
		}
		if len(s) < 4+tamanho {
			t.Fatalf("campo %s truncado", s[:2])
		}
		campos[s[:2]] = s[4 : 4+tamanho]
		s = s[4+tamanho:]
	}
	return campos
}

func TestPixEstruturaECRC(t *testing.T) {
	payload, err := MontarPayload(Pedido{Tipo: "pix",
		Chave: "123e4567-e89b-12d3-a456-426655440000", Nome: "Fulano de Tal",
		Cidade: "Brasília", Valor: 42.50, TxID: "AZULEJO475"})
	if err != nil {
		t.Fatal(err)
	}
	esperado := "00020126580014BR.GOV.BCB.PIX0136123e4567-e89b-12d3-a456-426655440000" +
		"520400005303986540542.505802BR5913FULANO DE TAL6008BRASILIA62140510AZULEJO47563048BBA"
	if payload != esperado {
		t.Errorf("pix:\n obtido   %s\n esperado %s", payload, esperado)
	}
	campos := parseEMV(t, payload)
	if campos["00"] != "01" || campos["52"] != "0000" || campos["53"] != "986" ||
		campos["54"] != "42.50" || campos["58"] != "BR" ||
		campos["59"] != "FULANO DE TAL" || campos["60"] != "BRASILIA" {
		t.Errorf("campos EMV inesperados: %v", campos)
	}
	conta := parseEMV(t, campos["26"])
	if conta["00"] != "BR.GOV.BCB.PIX" || conta["01"] != "123e4567-e89b-12d3-a456-426655440000" {
		t.Errorf("conta Pix inesperada: %v", conta)
	}
	adicional := parseEMV(t, campos["62"])
	if adicional["05"] != "AZULEJO475" {
		t.Errorf("txid inesperado: %v", adicional)
	}
	// CRC confere com o corpo + "6304"
	corpo := payload[:len(payload)-4]
	if crc := fmt.Sprintf("%04X", CRC16CCITT(corpo)); crc != payload[len(payload)-4:] {
		t.Errorf("CRC do payload %s, recalculado %s", payload[len(payload)-4:], crc)
	}
}

func TestPixSemValorETxidPadrao(t *testing.T) {
	payload, err := MontarPayload(Pedido{Tipo: "pix", Chave: "maria@exemplo.br",
		Nome: "Maria Çãõ de Souza e Silva Sauro", Cidade: "São Paulo de Olivença"})
	if err != nil {
		t.Fatal(err)
	}
	campos := parseEMV(t, payload)
	if _, temValor := campos["54"]; temValor {
		t.Error("Pix sem valor não deveria ter campo 54")
	}
	if len(campos["59"]) > 25 || len(campos["60"]) > 15 {
		t.Errorf("nome/cidade acima do limite: %q %q", campos["59"], campos["60"])
	}
	if campos["59"] != "MARIA CAO DE SOUZA E SILV" || campos["60"] != "SAO PAULO DE OL" {
		t.Errorf("normalização inesperada: %q %q", campos["59"], campos["60"])
	}
	if adicional := parseEMV(t, campos["62"]); adicional["05"] != "***" {
		t.Errorf("txid padrão = %q", adicional["05"])
	}
}

func TestPixErros(t *testing.T) {
	base := Pedido{Tipo: "pix", Chave: "x@exemplo.br", Nome: "Fulano", Cidade: "Brasília"}
	for _, muda := range []func(*Pedido){
		func(p *Pedido) { p.Chave = "" },
		func(p *Pedido) { p.Nome = "" },
		func(p *Pedido) { p.Cidade = "" },
		func(p *Pedido) { p.Valor = -1 },
		func(p *Pedido) { p.TxID = "com espaço" },
		func(p *Pedido) { p.TxID = strings.Repeat("a", 26) },
		func(p *Pedido) { p.Chave = strings.Repeat("a", 78) },
	} {
		p := base
		muda(&p)
		if _, err := MontarPayload(p); err == nil {
			t.Errorf("pix %+v deveria falhar", p)
		}
	}
}

func TestVCardEscape(t *testing.T) {
	payload, err := MontarPayload(Pedido{Tipo: "vcard", Nome: "Maria do Carmo Silva",
		Telefone: "+55 11 98765-4321", Email: "maria@exemplo.br",
		Empresa: "Cerâmica Azul, Lda.; filial", Cargo: "Mestra\nazulejista", Cidade: "São Paulo"})
	if err != nil {
		t.Fatal(err)
	}
	for _, trecho := range []string{
		"BEGIN:VCARD\r\n", "VERSION:3.0\r\n",
		"N:Silva;Maria do Carmo;;;\r\n", "FN:Maria do Carmo Silva\r\n",
		`ORG:Cerâmica Azul\, Lda.\; filial` + "\r\n",
		`TITLE:Mestra\nazulejista` + "\r\n",
		"TEL;TYPE=CELL:+55 11 98765-4321\r\n", "EMAIL:maria@exemplo.br\r\n",
		"ADR:;;;São Paulo;;;BR\r\n", "END:VCARD\r\n",
	} {
		if !strings.Contains(payload, trecho) {
			t.Errorf("vCard sem %q:\n%s", trecho, payload)
		}
	}
}

func TestVCardDobraEErros(t *testing.T) {
	longo := strings.Repeat("á", 60) // 120 octetos em UTF-8
	payload, err := MontarPayload(Pedido{Tipo: "vcard", Nome: "Ana", Empresa: longo})
	if err != nil {
		t.Fatal(err)
	}
	for _, linha := range strings.Split(payload, "\r\n") {
		if len(linha) > 75 {
			t.Errorf("linha do vCard com %d octetos: %q", len(linha), linha)
		}
	}
	if !strings.Contains(payload, "\r\n ") {
		t.Error("vCard longo sem continuação dobrada")
	}
	// desdobrar devolve a empresa inteira
	desdobrado := strings.ReplaceAll(payload, "\r\n ", "")
	if !strings.Contains(desdobrado, "ORG:"+longo) {
		t.Error("empresa não sobrevive à dobra")
	}
	if _, err := MontarPayload(Pedido{Tipo: "vcard"}); err == nil {
		t.Error("vCard sem nome deveria falhar")
	}
	if _, err := MontarPayload(Pedido{Tipo: "vcard", Nome: "Ana", Email: "sem-arroba"}); err == nil {
		t.Error("vCard com e-mail inválido deveria falhar")
	}
}

func TestTextoETipoDesconhecido(t *testing.T) {
	payload, err := MontarPayload(Pedido{Tipo: "texto", Texto: "  https://exemplo.br  "})
	if err != nil || payload != "https://exemplo.br" {
		t.Errorf("texto: %q %v", payload, err)
	}
	if _, err := MontarPayload(Pedido{Tipo: "texto", Texto: "   "}); err == nil {
		t.Error("texto vazio deveria falhar")
	}
	if _, err := MontarPayload(Pedido{Tipo: "boleto", Texto: "x"}); err == nil {
		t.Error("tipo desconhecido deveria falhar")
	}
}
