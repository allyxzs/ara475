package main

import (
	"bytes"
	"image/png"
	"strings"
	"testing"
)

// Matriz de referência de "HELLO WORLD" (modo byte, versão 1-Q,
// máscara automática). Conferida módulo a módulo contra uma
// implementação independente do encoder durante o desenvolvimento;
// os bits de formato/versão e as capacidades abaixo são os valores
// tabelados da norma.
var matrizReferenciaHelloWorldQ = []string{
	"111111101001001111111",
	"100000100100001000001",
	"101110101001001011101",
	"101110101011001011101",
	"101110100110101011101",
	"100000101101001000001",
	"111111101010101111111",
	"000000001011100000000",
	"010101111001111101101",
	"001111000100001100010",
	"010010110101100101101",
	"101110010111101011011",
	"010110101011011110100",
	"000000001100100010100",
	"111111101101001111110",
	"100000101111100100001",
	"101110100100111000110",
	"101110101010000111111",
	"101110100010101010101",
	"100000101011010000000",
	"111111100010100101110",
}

func TestMatrizReferencia(t *testing.T) {
	c, err := Gerar("HELLO WORLD", NivelQ, -1)
	if err != nil {
		t.Fatal(err)
	}
	if c.Versao != 1 || c.Tamanho != 21 || c.Mascara != 7 || c.Penalidade != 1027 || c.Escuros != 230 {
		t.Fatalf("versão %d tamanho %d máscara %d penalidade %d escuros %d",
			c.Versao, c.Tamanho, c.Mascara, c.Penalidade, c.Escuros)
	}
	for y, linha := range c.Matriz() {
		if linha != matrizReferenciaHelloWorldQ[y] {
			t.Errorf("linha %d:\n obtida %s\n esperada %s", y, linha, matrizReferenciaHelloWorldQ[y])
		}
	}
}

func TestBitsFormatoConhecidos(t *testing.T) {
	// tabela da norma para máscara 0
	esperados := map[Nivel]string{
		NivelL: "111011111000100",
		NivelM: "101010000010010",
		NivelQ: "011010101011111",
		NivelH: "001011010001001",
	}
	for nivel, esperado := range esperados {
		bits := bitsFormato(nivel, 0)
		var sb strings.Builder
		for i := 14; i >= 0; i-- {
			if (bits>>uint(i))&1 == 1 {
				sb.WriteByte('1')
			} else {
				sb.WriteByte('0')
			}
		}
		if sb.String() != esperado {
			t.Errorf("formato %s máscara 0: %s, esperado %s", nivel, sb.String(), esperado)
		}
	}
}

func TestBitsVersaoConhecidos(t *testing.T) {
	casos := map[int]string{
		7:  "000111110010010100",
		8:  "001000010110111100",
		40: "101000110001101001",
	}
	for versao, esperado := range casos {
		bits := bitsVersao(versao)
		var sb strings.Builder
		for i := 17; i >= 0; i-- {
			if (bits>>uint(i))&1 == 1 {
				sb.WriteByte('1')
			} else {
				sb.WriteByte('0')
			}
		}
		if sb.String() != esperado {
			t.Errorf("versão %d: %s, esperado %s", versao, sb.String(), esperado)
		}
	}
}

func TestCapacidadesConhecidas(t *testing.T) {
	// capacidades do modo byte tabeladas na norma
	casos := []struct {
		versao int
		nivel  Nivel
		bytes  int
	}{
		{1, NivelL, 17}, {1, NivelM, 14}, {1, NivelQ, 11}, {1, NivelH, 7},
		{2, NivelL, 32}, {2, NivelM, 26}, {2, NivelQ, 20}, {2, NivelH, 14},
		{5, NivelL, 106}, {5, NivelM, 84}, {5, NivelQ, 60}, {5, NivelH, 44},
		{10, NivelL, 271}, {10, NivelM, 213}, {10, NivelQ, 151}, {10, NivelH, 119},
		{20, NivelL, 858}, {20, NivelM, 666}, {20, NivelQ, 482}, {20, NivelH, 382},
		{25, NivelL, 1273}, {25, NivelM, 997}, {25, NivelQ, 715}, {25, NivelH, 535},
		{30, NivelL, 1732}, {30, NivelM, 1370}, {30, NivelQ, 982}, {30, NivelH, 742},
		{40, NivelL, 2953}, {40, NivelM, 2331}, {40, NivelQ, 1663}, {40, NivelH, 1273},
	}
	for _, caso := range casos {
		if got := CapacidadeBytes(caso.versao, caso.nivel); got != caso.bytes {
			t.Errorf("capacidade v%d-%s = %d, esperado %d", caso.versao, caso.nivel, got, caso.bytes)
		}
	}
}

func TestDivisorRSConhecido(t *testing.T) {
	// gerador de grau 7: coeficientes α^87 α^229 α^146 α^149 α^238 α^102 α^21
	esperado := []byte{127, 122, 154, 164, 11, 68, 117}
	div := divisorRS(7)
	if !bytes.Equal(div, esperado) {
		t.Errorf("divisorRS(7) = %v, esperado %v", div, esperado)
	}
	esperado10 := []byte{216, 194, 159, 111, 199, 94, 95, 113, 157, 193}
	if div := divisorRS(10); !bytes.Equal(div, esperado10) {
		t.Errorf("divisorRS(10) = %v, esperado %v", div, esperado10)
	}
}

func TestCodewordsHelloWorld(t *testing.T) {
	// modo byte + contagem 11 + "HELLO WORLD" + terminador, v1-Q (13 dados)
	dados := codewordsDeDados([]byte("HELLO WORLD"), 1, NivelQ)
	esperado := []byte{64, 180, 132, 84, 196, 196, 242, 5, 116, 245, 36, 196, 64}
	if !bytes.Equal(dados, esperado) {
		t.Errorf("codewords de dados = %v, esperado %v", dados, esperado)
	}
	c, err := Gerar("HELLO WORLD", NivelQ, -1)
	if err != nil {
		t.Fatal(err)
	}
	esperadoTudo := []byte{64, 180, 132, 84, 196, 196, 242, 5, 116, 245, 36, 196, 64,
		43, 245, 36, 39, 171, 198, 24, 185, 196, 41, 84, 197, 159}
	if !bytes.Equal(c.Codewords, esperadoTudo) {
		t.Errorf("codewords com ECC = %v, esperado %v", c.Codewords, esperadoTudo)
	}
}

// decodificar lê a matriz de volta: desfaz a máscara, segue o
// zigue-zague, desentrelaça os blocos, confere o Reed–Solomon de
// cada bloco (resto zero) e devolve o payload do modo byte.
func decodificar(t *testing.T, c *Codigo) string {
	t.Helper()
	base := novaMatriz(c.Versao)
	base.desenharFuncoes()
	var bits []bool
	for direita := c.Tamanho - 1; direita >= 1; direita -= 2 {
		if direita == 6 {
			direita = 5
		}
		for vert := 0; vert < c.Tamanho; vert++ {
			for j := 0; j < 2; j++ {
				x := direita - j
				y := vert
				if ((direita + 1) & 2) == 0 {
					y = c.Tamanho - 1 - vert
				}
				if base.funcao[y][x] {
					continue
				}
				escuro := c.Modulos[y][x]
				if mascaraAplica(c.Mascara, x, y) {
					escuro = !escuro
				}
				bits = append(bits, escuro)
			}
		}
	}
	totalCW := modulosBrutos(c.Versao) / 8
	codewords := make([]byte, totalCW)
	for i := 0; i < totalCW*8; i++ {
		if bits[i] {
			codewords[i/8] |= 1 << uint(7-i%8)
		}
	}
	if !bytes.Equal(codewords, c.Codewords) {
		t.Fatalf("codewords lidos da matriz diferem dos gerados")
	}
	// desentrelaça
	blocos := numBlocos[c.Nivel][c.Versao]
	ecc := eccPorBloco[c.Nivel][c.Versao]
	blocosCurtos := blocos - totalCW%blocos
	tamCurto := totalCW / blocos
	tamDados := make([]int, blocos)
	for i := range tamDados {
		tamDados[i] = tamCurto - ecc
		if i >= blocosCurtos {
			tamDados[i]++
		}
	}
	dadosBloco := make([][]byte, blocos)
	eccBloco := make([][]byte, blocos)
	k := 0
	for i := 0; i < tamCurto-ecc+1; i++ {
		for b := 0; b < blocos; b++ {
			if i < tamDados[b] {
				dadosBloco[b] = append(dadosBloco[b], codewords[k])
				k++
			}
		}
	}
	for i := 0; i < ecc; i++ {
		for b := 0; b < blocos; b++ {
			eccBloco[b] = append(eccBloco[b], codewords[k])
			k++
		}
	}
	divisor := divisorRS(ecc)
	var dados []byte
	for b := 0; b < blocos; b++ {
		if resto := restoRS(append(append([]byte{}, dadosBloco[b]...), eccBloco[b]...), divisor); !bytes.Equal(resto, make([]byte, ecc)) {
			t.Fatalf("bloco %d: resto RS não é zero: %v", b, resto)
		}
		dados = append(dados, dadosBloco[b]...)
	}
	// lê modo byte
	ler := func(pos, n int) int {
		v := 0
		for i := 0; i < n; i++ {
			bit := (dados[(pos+i)/8] >> uint(7-(pos+i)%8)) & 1
			v = v<<1 | int(bit)
		}
		return v
	}
	if modo := ler(0, 4); modo != 0b0100 {
		t.Fatalf("modo lido %04b, esperado 0100 (byte)", modo)
	}
	n := bitsContagem(c.Versao)
	quantidade := ler(4, n)
	saida := make([]byte, quantidade)
	for i := range saida {
		saida[i] = byte(ler(4+n+i*8, 8))
	}
	return string(saida)
}

func TestIdaEVolta(t *testing.T) {
	casos := []struct {
		payload string
		nivel   Nivel
	}{
		{"A", NivelH},
		{"HELLO WORLD", NivelQ},
		{"https://exemplo.br/azulejo", NivelM},
		{"Azulejo português: çãõ é í — UTF-8 no modo byte", NivelM},
		{strings.Repeat("pix-", 60), NivelQ},        // versão de dois dígitos, vários blocos
		{strings.Repeat("0123456789", 120), NivelL}, // >1000 bytes
		{strings.Repeat("z", 1273), NivelH},         // teto da v40-H
		{strings.Repeat("y", 2953), NivelL},         // teto absoluto v40-L
	}
	for _, caso := range casos {
		c, err := Gerar(caso.payload, caso.nivel, -1)
		if err != nil {
			t.Fatalf("%d bytes %s: %v", len(caso.payload), caso.nivel, err)
		}
		if lido := decodificar(t, c); lido != caso.payload {
			t.Errorf("ida e volta %s v%d: payload lido difere (%d vs %d bytes)",
				caso.nivel, c.Versao, len(lido), len(caso.payload))
		}
	}
}

func TestTodasVersoesENiveis(t *testing.T) {
	for versao := 1; versao <= 40; versao++ {
		for _, nivel := range []Nivel{NivelL, NivelM, NivelQ, NivelH} {
			payload := strings.Repeat("a", CapacidadeBytes(versao, nivel))
			c, err := gerarVersao(payload, nivel, -1, versao)
			if err != nil {
				t.Fatalf("v%d-%s cheia: %v", versao, nivel, err)
			}
			if c.Tamanho != versao*4+17 {
				t.Fatalf("v%d: tamanho %d", versao, c.Tamanho)
			}
			if lido := decodificar(t, c); lido != payload {
				t.Fatalf("v%d-%s cheia: ida e volta falhou", versao, nivel)
			}
		}
	}
}

func TestMascaraForcadaEAutomatica(t *testing.T) {
	auto, err := Gerar("https://exemplo.br/azulejo", NivelM, -1)
	if err != nil {
		t.Fatal(err)
	}
	if auto.Mascara != 3 || auto.Penalidade != 1213 {
		t.Fatalf("automática: máscara %d penalidade %d", auto.Mascara, auto.Penalidade)
	}
	for mascara := 0; mascara < 8; mascara++ {
		c, err := Gerar("https://exemplo.br/azulejo", NivelM, mascara)
		if err != nil {
			t.Fatal(err)
		}
		if c.Mascara != mascara || c.Penalidade != auto.Penalidades[mascara] {
			t.Errorf("máscara %d: penalidade %d vs tabela %d", mascara, c.Penalidade, auto.Penalidades[mascara])
		}
		if c.Penalidade < auto.Penalidade {
			t.Errorf("máscara %d tem penalidade menor que a escolhida", mascara)
		}
		if lido := decodificar(t, c); lido != auto.Payload {
			t.Errorf("máscara %d: ida e volta falhou", mascara)
		}
	}
}

func TestErrosDoEncoder(t *testing.T) {
	if _, err := Gerar("", NivelM, -1); err == nil {
		t.Error("payload vazio deveria falhar")
	}
	if _, err := Gerar(strings.Repeat("x", 2954), NivelL, -1); err == nil {
		t.Error("payload acima da v40-L deveria falhar")
	}
	if _, err := Gerar("abc", NivelM, 8); err == nil {
		t.Error("máscara 8 deveria falhar")
	}
	if _, err := ParseNivel("Z"); err == nil {
		t.Error("nível Z deveria falhar")
	}
	if nivel, err := ParseNivel("q"); err != nil || nivel != NivelQ {
		t.Errorf("ParseNivel(q) = %v, %v", nivel, err)
	}
}

func TestLocalizadoresETiming(t *testing.T) {
	c, err := Gerar("teste", NivelM, -1)
	if err != nil {
		t.Fatal(err)
	}
	// centro e anel dos três localizadores
	for _, centro := range [][2]int{{3, 3}, {c.Tamanho - 4, 3}, {3, c.Tamanho - 4}} {
		if !c.Modulos[centro[1]][centro[0]] {
			t.Errorf("centro do localizador %v claro", centro)
		}
		if c.Modulos[centro[1]-2][centro[0]] {
			t.Errorf("anel claro do localizador %v escuro", centro)
		}
	}
	// timing alterna entre os localizadores
	for i := 8; i < c.Tamanho-8; i++ {
		if c.Modulos[6][i] != (i%2 == 0) || c.Modulos[i][6] != (i%2 == 0) {
			t.Errorf("timing quebrado em %d", i)
		}
	}
	// módulo escuro fixo
	if !c.Modulos[c.Tamanho-8][8] {
		t.Error("módulo escuro fixo claro")
	}
}

func TestSaidas(t *testing.T) {
	c, err := Gerar("HELLO WORLD", NivelQ, -1)
	if err != nil {
		t.Fatal(err)
	}
	svg := c.SVG()
	if !strings.HasPrefix(svg, "<svg ") || !strings.Contains(svg, `viewBox="0 0 29 29"`) {
		t.Errorf("SVG inesperado: %.80s", svg)
	}
	if n := strings.Count(svg, "M"); n != c.Escuros {
		t.Errorf("SVG tem %d quadradinhos, escuros %d", n, c.Escuros)
	}
	pngBytes, err := c.PNG(10)
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(pngBytes))
	if err != nil {
		t.Fatal(err)
	}
	if lado := img.Bounds().Dx(); lado != 290 { // (21+8)*10
		t.Errorf("PNG com %dpx, esperado 290", lado)
	}
	// canto da zona de silêncio claro; centro do localizador escuro
	r, g, b, _ := img.At(0, 0).RGBA()
	if r>>8 != 255 || g>>8 != 255 || b>>8 != 255 {
		t.Error("zona de silêncio do PNG não é branca")
	}
	r, _, _, _ = img.At((3+4)*10+5, (3+4)*10+5).RGBA()
	if r>>8 != 0x17 {
		t.Error("centro do localizador do PNG não é cobalto")
	}
	if _, err := c.PNG(0); err == nil {
		t.Error("escala 0 deveria falhar")
	}
	texto := c.Texto()
	linhas := strings.Split(strings.TrimSuffix(texto, "\n"), "\n")
	if len(linhas) != 15 { // (21+8) módulos / 2 por linha, arredondado
		t.Errorf("texto com %d linhas, esperado 15", len(linhas))
	}
	if !strings.Contains(texto, "█") {
		t.Error("texto sem blocos")
	}
}

func TestDemoAncoras(t *testing.T) {
	rel, err := Demo()
	if err != nil {
		t.Fatal(err)
	}
	if len(rel.Exemplos) != 4 {
		t.Fatalf("demo com %d exemplos", len(rel.Exemplos))
	}
	esperados := []struct {
		tipo    string
		versao  int
		mascara int
		escuros int
	}{
		{"texto", 2, 3, 338},
		{"wifi", 4, 6, 599},
		{"pix", 9, 2, 1368},
		{"vcard", 11, 5, 1945},
	}
	for i, esperado := range esperados {
		ex := rel.Exemplos[i]
		if ex.Tipo != esperado.tipo || ex.Versao != esperado.versao ||
			ex.Mascara != esperado.mascara || ex.Escuros != esperado.escuros {
			t.Errorf("exemplo %d: %+v", i, ex)
		}
	}
	if !strings.HasSuffix(rel.Exemplos[2].Payload, "63048BBA") {
		t.Errorf("Pix da demo sem o CRC esperado: %s", rel.Exemplos[2].Payload)
	}
	// determinística: gerar de novo dá o mesmo
	rel2, err := Demo()
	if err != nil {
		t.Fatal(err)
	}
	for i := range rel.Exemplos {
		if rel.Exemplos[i].Payload != rel2.Exemplos[i].Payload ||
			strings.Join(rel.Exemplos[i].Matriz, "") != strings.Join(rel2.Exemplos[i].Matriz, "") {
			t.Errorf("demo não determinística no exemplo %d", i)
		}
	}
}

func TestGraficoDeterministico(t *testing.T) {
	g1, g2 := gerarGrafico(), gerarGrafico()
	if g1 != g2 {
		t.Error("gráfico não determinístico")
	}
	for _, trecho := range []string{"Quantos bytes cabem num azulejo?", "versão 40-L: 2953 bytes",
		"versão 1-H: 7 bytes", "demo — texto: v2"} {
		if !strings.Contains(g1, trecho) {
			t.Errorf("gráfico sem %q", trecho)
		}
	}
}
