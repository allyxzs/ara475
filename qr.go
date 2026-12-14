package main

// Encoder QR Code próprio, só stdlib: modo byte, versões 1–40,
// Reed–Solomon sobre GF(256), entrelaçamento de blocos, as 8 máscaras
// avaliadas pelas regras de penalidade da norma e informações de
// formato/versão com BCH. Nenhuma biblioteca de QR é usada.

import (
	"fmt"
	"strings"
)

// Nivel é o nível de correção de erros.
type Nivel int

const (
	NivelL Nivel = iota // ~7%
	NivelM              // ~15%
	NivelQ              // ~25%
	NivelH              // ~30%
)

func (n Nivel) String() string {
	return []string{"L", "M", "Q", "H"}[n]
}

// Descricao devolve a recuperação aproximada do nível.
func (n Nivel) Descricao() string {
	return []string{"L (~7%)", "M (~15%)", "Q (~25%)", "H (~30%)"}[n]
}

// bitsFormato são os 2 bits do nível na informação de formato.
func (n Nivel) bitsFormato() int {
	return []int{1, 0, 3, 2}[n]
}

// ParseNivel aceita "L", "M", "Q" ou "H" (maiúsculas ou minúsculas).
func ParseNivel(s string) (Nivel, error) {
	switch strings.ToUpper(strings.TrimSpace(s)) {
	case "L":
		return NivelL, nil
	case "M":
		return NivelM, nil
	case "Q":
		return NivelQ, nil
	case "H":
		return NivelH, nil
	}
	return NivelM, fmt.Errorf("nível de correção inválido %q (use L, M, Q ou H)", s)
}

// Tabelas da norma (índice 0 é enchimento; versões 1–40).
var eccPorBloco = [4][41]int{
	{-1, 7, 10, 15, 20, 26, 18, 20, 24, 30, 18, 20, 24, 26, 30, 22, 24, 28, 30, 28, 28, 28, 28, 30, 30, 26, 28, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30},  // L
	{-1, 10, 16, 26, 18, 24, 16, 18, 22, 22, 26, 30, 22, 22, 24, 24, 28, 28, 26, 26, 26, 26, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28}, // M
	{-1, 13, 22, 18, 26, 18, 24, 18, 22, 20, 24, 28, 26, 24, 20, 30, 24, 28, 28, 26, 30, 28, 30, 30, 30, 30, 28, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30}, // Q
	{-1, 17, 28, 22, 16, 22, 28, 26, 26, 24, 28, 24, 28, 22, 24, 24, 30, 28, 28, 26, 28, 30, 24, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30}, // H
}

var numBlocos = [4][41]int{
	{-1, 1, 1, 1, 1, 1, 2, 2, 2, 2, 4, 4, 4, 4, 4, 6, 6, 6, 6, 7, 8, 8, 9, 9, 10, 12, 12, 12, 13, 14, 15, 16, 17, 18, 19, 19, 20, 21, 22, 24, 25},              // L
	{-1, 1, 1, 1, 2, 2, 4, 4, 4, 5, 5, 5, 8, 9, 9, 10, 10, 11, 13, 14, 16, 17, 17, 18, 20, 21, 23, 25, 26, 28, 29, 31, 33, 35, 37, 38, 40, 43, 45, 47, 49},     // M
	{-1, 1, 1, 2, 2, 4, 4, 6, 6, 8, 8, 8, 10, 12, 16, 12, 17, 16, 18, 21, 20, 23, 23, 25, 27, 29, 34, 34, 35, 38, 40, 43, 45, 48, 51, 53, 56, 59, 62, 65, 68},  // Q
	{-1, 1, 1, 2, 4, 4, 4, 5, 6, 8, 8, 11, 11, 16, 16, 18, 16, 19, 21, 25, 25, 25, 34, 30, 32, 35, 37, 40, 42, 45, 48, 51, 54, 57, 60, 63, 66, 70, 74, 77, 81}, // H
}

// modulosBrutos é o nº de módulos de dados (sem função) da versão.
func modulosBrutos(versao int) int {
	resultado := (16*versao+128)*versao + 64
	if versao >= 2 {
		numAlinh := versao/7 + 2
		resultado -= (25*numAlinh-10)*numAlinh - 55
		if versao >= 7 {
			resultado -= 36
		}
	}
	return resultado
}

// codewordsDados é o nº de codewords de dados da versão/nível.
func codewordsDados(versao int, nivel Nivel) int {
	return modulosBrutos(versao)/8 - eccPorBloco[nivel][versao]*numBlocos[nivel][versao]
}

// CapacidadeBytes é quantos bytes cabem no modo byte.
func CapacidadeBytes(versao int, nivel Nivel) int {
	bits := codewordsDados(versao, nivel)*8 - 4 - bitsContagem(versao)
	return bits / 8
}

func bitsContagem(versao int) int {
	if versao <= 9 {
		return 8
	}
	return 16
}

// --- GF(256) com polinômio primitivo x^8+x^4+x^3+x^2+1 (0x11D) ---

var gfExp [512]byte
var gfLog [256]byte

func init() {
	x := 1
	for i := 0; i < 255; i++ {
		gfExp[i] = byte(x)
		gfLog[x] = byte(i)
		x <<= 1
		if x&0x100 != 0 {
			x ^= 0x11D
		}
	}
	for i := 255; i < 512; i++ {
		gfExp[i] = gfExp[i-255]
	}
}

func gfMul(a, b byte) byte {
	if a == 0 || b == 0 {
		return 0
	}
	return gfExp[int(gfLog[a])+int(gfLog[b])]
}

// divisorRS devolve os coeficientes do polinômio gerador de grau dado.
func divisorRS(grau int) []byte {
	res := make([]byte, grau)
	res[grau-1] = 1
	raiz := byte(1)
	for i := 0; i < grau; i++ {
		for j := range res {
			res[j] = gfMul(res[j], raiz)
			if j+1 < len(res) {
				res[j] ^= res[j+1]
			}
		}
		raiz = gfMul(raiz, 0x02)
	}
	return res
}

// restoRS calcula os codewords de correção de um bloco de dados.
func restoRS(dados, divisor []byte) []byte {
	res := make([]byte, len(divisor))
	for _, b := range dados {
		fator := b ^ res[0]
		copy(res, res[1:])
		res[len(res)-1] = 0
		for i := range res {
			res[i] ^= gfMul(divisor[i], fator)
		}
	}
	return res
}

// --- fluxo de bits ---

type fluxoBits struct {
	bits []bool
}

func (f *fluxoBits) escrever(valor, n int) {
	for i := n - 1; i >= 0; i-- {
		f.bits = append(f.bits, (valor>>uint(i))&1 == 1)
	}
}

// codewordsDeDados monta modo+contagem+dados+terminador+enchimento.
func codewordsDeDados(dados []byte, versao int, nivel Nivel) []byte {
	capacidadeBits := codewordsDados(versao, nivel) * 8
	var f fluxoBits
	f.escrever(0b0100, 4) // modo byte
	f.escrever(len(dados), bitsContagem(versao))
	for _, b := range dados {
		f.escrever(int(b), 8)
	}
	// terminador de até 4 zeros, alinhamento ao byte e bytes EC 11
	term := capacidadeBits - len(f.bits)
	if term > 4 {
		term = 4
	}
	f.escrever(0, term)
	for len(f.bits)%8 != 0 {
		f.bits = append(f.bits, false)
	}
	for pad := 0xEC; len(f.bits) < capacidadeBits; pad ^= 0xEC ^ 0x11 {
		f.escrever(pad, 8)
	}
	out := make([]byte, len(f.bits)/8)
	for i, bit := range f.bits {
		if bit {
			out[i/8] |= 1 << uint(7-i%8)
		}
	}
	return out
}

// entrelacar divide em blocos, calcula ECC de cada um e entrelaça.
func entrelacar(dados []byte, versao int, nivel Nivel) []byte {
	blocos := numBlocos[nivel][versao]
	ecc := eccPorBloco[nivel][versao]
	totalBruto := modulosBrutos(versao) / 8
	blocosCurtos := blocos - totalBruto%blocos
	tamCurto := totalBruto / blocos
	divisor := divisorRS(ecc)

	type bloco struct{ dados, ecc []byte }
	bs := make([]bloco, blocos)
	k := 0
	for i := 0; i < blocos; i++ {
		tamDados := tamCurto - ecc
		if i >= blocosCurtos {
			tamDados++
		}
		bs[i].dados = dados[k : k+tamDados]
		k += tamDados
		bs[i].ecc = restoRS(bs[i].dados, divisor)
	}
	var out []byte
	maxDados := tamCurto - ecc + 1
	for i := 0; i < maxDados; i++ {
		for _, b := range bs {
			if i < len(b.dados) {
				out = append(out, b.dados[i])
			}
		}
	}
	for i := 0; i < ecc; i++ {
		for _, b := range bs {
			out = append(out, b.ecc[i])
		}
	}
	return out
}

// Codigo é um QR pronto: matriz de módulos e os números da escolha.
type Codigo struct {
	Payload     string
	Nivel       Nivel
	Versao      int
	Mascara     int
	Tamanho     int // módulos por lado (sem zona de silêncio)
	Modulos     [][]bool
	Penalidade  int
	Penalidades [8]int
	Escuros     int
	Capacidade  int // bytes que caberiam nesta versão/nível
	Codewords   []byte
}

// Matriz devolve as linhas como strings de '1' (escuro) e '0'.
func (c *Codigo) Matriz() []string {
	linhas := make([]string, c.Tamanho)
	for y := range c.Modulos {
		var sb strings.Builder
		for _, m := range c.Modulos[y] {
			if m {
				sb.WriteByte('1')
			} else {
				sb.WriteByte('0')
			}
		}
		linhas[y] = sb.String()
	}
	return linhas
}

// Gerar codifica o payload na menor versão que couber (1–40),
// escolhendo a máscara de menor penalidade. mascaraForcada -1 = automática.
func Gerar(payload string, nivel Nivel, mascaraForcada int) (*Codigo, error) {
	return gerarVersao(payload, nivel, mascaraForcada, 0)
}

// gerarVersao permite forçar a versão (0 = menor possível) — usada em testes.
func gerarVersao(payload string, nivel Nivel, mascaraForcada, versaoForcada int) (*Codigo, error) {
	dados := []byte(payload)
	if len(dados) == 0 {
		return nil, fmt.Errorf("payload vazio: nada para codificar")
	}
	if mascaraForcada < -1 || mascaraForcada > 7 {
		return nil, fmt.Errorf("máscara inválida %d (use -1 para automática ou 0–7)", mascaraForcada)
	}
	versao := versaoForcada
	if versao == 0 {
		for v := 1; v <= 40; v++ {
			if len(dados) <= CapacidadeBytes(v, nivel) {
				versao = v
				break
			}
		}
		if versao == 0 {
			return nil, fmt.Errorf("payload de %d bytes não cabe nem na versão 40-%s (máx. %d bytes no modo byte)",
				len(dados), nivel, CapacidadeBytes(40, nivel))
		}
	} else if len(dados) > CapacidadeBytes(versao, nivel) {
		return nil, fmt.Errorf("payload de %d bytes não cabe na versão %d-%s (máx. %d bytes)",
			len(dados), versao, nivel, CapacidadeBytes(versao, nivel))
	}

	codewords := entrelacar(codewordsDeDados(dados, versao, nivel), versao, nivel)

	base := novaMatriz(versao)
	base.desenharFuncoes()
	base.colocarDados(codewords)

	var melhor *Codigo
	var penalidades [8]int
	for mascara := 0; mascara < 8; mascara++ {
		m := base.clonar()
		m.aplicarMascara(mascara)
		m.desenharFormato(mascara, nivel)
		pen := m.penalidade()
		penalidades[mascara] = pen
		if mascaraForcada >= 0 && mascara != mascaraForcada {
			continue
		}
		if melhor == nil || pen < melhor.Penalidade {
			escuros := 0
			for _, linha := range m.modulos {
				for _, v := range linha {
					if v {
						escuros++
					}
				}
			}
			melhor = &Codigo{
				Payload: payload, Nivel: nivel, Versao: versao, Mascara: mascara,
				Tamanho: m.tamanho, Modulos: m.modulos, Penalidade: pen,
				Escuros: escuros, Capacidade: CapacidadeBytes(versao, nivel),
				Codewords: codewords,
			}
		}
	}
	melhor.Penalidades = penalidades
	return melhor, nil
}

// --- matriz ---

type matriz struct {
	tamanho int
	versao  int
	modulos [][]bool
	funcao  [][]bool
}

func novaMatriz(versao int) *matriz {
	tam := versao*4 + 17
	m := &matriz{tamanho: tam, versao: versao}
	m.modulos = make([][]bool, tam)
	m.funcao = make([][]bool, tam)
	for i := range m.modulos {
		m.modulos[i] = make([]bool, tam)
		m.funcao[i] = make([]bool, tam)
	}
	return m
}

func (m *matriz) clonar() *matriz {
	c := &matriz{tamanho: m.tamanho, versao: m.versao}
	c.modulos = make([][]bool, m.tamanho)
	c.funcao = m.funcao // só leitura depois da base
	for i := range m.modulos {
		c.modulos[i] = append([]bool(nil), m.modulos[i]...)
	}
	return c
}

func (m *matriz) porFuncao(x, y int, escuro bool) {
	if 0 <= x && x < m.tamanho && 0 <= y && y < m.tamanho {
		m.modulos[y][x] = escuro
		m.funcao[y][x] = true
	}
}

func (m *matriz) desenharFuncoes() {
	// padrões de sincronismo (timing)
	for i := 0; i < m.tamanho; i++ {
		m.porFuncao(6, i, i%2 == 0)
		m.porFuncao(i, 6, i%2 == 0)
	}
	// localizadores (finders) nos três cantos
	m.desenharLocalizador(3, 3)
	m.desenharLocalizador(m.tamanho-4, 3)
	m.desenharLocalizador(3, m.tamanho-4)
	// alinhamento
	pos := posicoesAlinhamento(m.versao)
	for i, y := range pos {
		for j, x := range pos {
			// pula os três cantos ocupados pelos localizadores
			if !((i == 0 && j == 0) || (i == 0 && j == len(pos)-1) || (i == len(pos)-1 && j == 0)) {
				m.desenharAlinhamento(x, y)
			}
		}
	}
	// reserva o formato (desenhado de verdade por máscara) e a versão
	m.desenharFormato(0, NivelM)
	if m.versao >= 7 {
		m.desenharVersao()
	}
}

func (m *matriz) desenharLocalizador(cx, cy int) {
	for dy := -4; dy <= 4; dy++ {
		for dx := -4; dx <= 4; dx++ {
			dist := max(abs(dx), abs(dy))
			m.porFuncao(cx+dx, cy+dy, dist != 2 && dist != 4)
		}
	}
}

func (m *matriz) desenharAlinhamento(cx, cy int) {
	for dy := -2; dy <= 2; dy++ {
		for dx := -2; dx <= 2; dx++ {
			m.porFuncao(cx+dx, cy+dy, max(abs(dx), abs(dy)) != 1)
		}
	}
}

func posicoesAlinhamento(versao int) []int {
	if versao == 1 {
		return nil
	}
	num := versao/7 + 2
	passo := (versao*4 + num*2 + 1) / (num*2 - 2) * 2
	if versao == 32 {
		passo = 26
	}
	pos := make([]int, num)
	pos[0] = 6
	for i, p := num-1, versao*4+10; i >= 1; i, p = i-1, p-passo {
		pos[i] = p
	}
	return pos
}

// bitsFormato calcula os 15 bits de formato (BCH + máscara 0x5412).
func bitsFormato(nivel Nivel, mascara int) int {
	dado := nivel.bitsFormato()<<3 | mascara
	rem := dado
	for i := 0; i < 10; i++ {
		rem = (rem << 1) ^ ((rem >> 9) * 0x537)
	}
	return ((dado << 10) | rem) ^ 0x5412
}

func (m *matriz) desenharFormato(mascara int, nivel Nivel) {
	bits := bitsFormato(nivel, mascara)
	pegar := func(i int) bool { return (bits>>uint(i))&1 == 1 }
	// primeira cópia, em volta do localizador superior esquerdo
	for i := 0; i <= 5; i++ {
		m.porFuncao(8, i, pegar(i))
	}
	m.porFuncao(8, 7, pegar(6))
	m.porFuncao(8, 8, pegar(7))
	m.porFuncao(7, 8, pegar(8))
	for i := 9; i < 15; i++ {
		m.porFuncao(14-i, 8, pegar(i))
	}
	// segunda cópia, dividida entre os outros dois cantos
	for i := 0; i < 8; i++ {
		m.porFuncao(m.tamanho-1-i, 8, pegar(i))
	}
	for i := 8; i < 15; i++ {
		m.porFuncao(8, m.tamanho-15+i, pegar(i))
	}
	m.porFuncao(8, m.tamanho-8, true) // módulo escuro fixo
}

// bitsVersao calcula os 18 bits de versão (versões ≥ 7).
func bitsVersao(versao int) int {
	rem := versao
	for i := 0; i < 12; i++ {
		rem = (rem << 1) ^ ((rem >> 11) * 0x1F25)
	}
	return versao<<12 | rem
}

func (m *matriz) desenharVersao() {
	bits := bitsVersao(m.versao)
	for i := 0; i < 18; i++ {
		escuro := (bits>>uint(i))&1 == 1
		m.porFuncao(m.tamanho-11+i%3, i/3, escuro)
		m.porFuncao(i/3, m.tamanho-11+i%3, escuro)
	}
}

// colocarDados escreve os codewords em zigue-zague a partir do canto
// inferior direito, pulando a coluna 6. Bits restantes ficam claros
// (bits de resto da norma) e recebem máscara como os demais.
func (m *matriz) colocarDados(codewords []byte) {
	i := 0 // índice do bit
	total := len(codewords) * 8
	for direita := m.tamanho - 1; direita >= 1; direita -= 2 {
		if direita == 6 {
			direita = 5
		}
		for vert := 0; vert < m.tamanho; vert++ {
			for j := 0; j < 2; j++ {
				x := direita - j
				sobe := ((direita + 1) & 2) == 0
				y := vert
				if sobe {
					y = m.tamanho - 1 - vert
				}
				if !m.funcao[y][x] {
					escuro := false
					if i < total {
						escuro = (codewords[i/8]>>uint(7-i%8))&1 == 1
					}
					m.modulos[y][x] = escuro
					i++
				}
			}
		}
	}
}

func mascaraAplica(mascara, x, y int) bool {
	switch mascara {
	case 0:
		return (x+y)%2 == 0
	case 1:
		return y%2 == 0
	case 2:
		return x%3 == 0
	case 3:
		return (x+y)%3 == 0
	case 4:
		return (x/3+y/2)%2 == 0
	case 5:
		return (x*y)%2+(x*y)%3 == 0
	case 6:
		return ((x*y)%2+(x*y)%3)%2 == 0
	default: // 7
		return ((x+y)%2+(x*y)%3)%2 == 0
	}
}

func (m *matriz) aplicarMascara(mascara int) {
	for y := 0; y < m.tamanho; y++ {
		for x := 0; x < m.tamanho; x++ {
			if !m.funcao[y][x] && mascaraAplica(mascara, x, y) {
				m.modulos[y][x] = !m.modulos[y][x]
			}
		}
	}
}

// penalidade aplica as quatro regras de avaliação da norma.
func (m *matriz) penalidade() int {
	resultado := 0
	historico := make([]int, 7)
	// regras 1 e 3 nas linhas
	for y := 0; y < m.tamanho; y++ {
		cor, corrida := false, 0
		for i := range historico {
			historico[i] = 0
		}
		for x := 0; x < m.tamanho; x++ {
			if m.modulos[y][x] == cor {
				corrida++
				if corrida == 5 {
					resultado += 3
				} else if corrida > 5 {
					resultado++
				}
			} else {
				m.historicoAdicionar(corrida, historico)
				if !cor {
					resultado += m.padroesLocalizador(historico) * 40
				}
				cor, corrida = m.modulos[y][x], 1
			}
		}
		resultado += m.terminarEContar(cor, corrida, historico) * 40
	}
	// regras 1 e 3 nas colunas
	for x := 0; x < m.tamanho; x++ {
		cor, corrida := false, 0
		for i := range historico {
			historico[i] = 0
		}
		for y := 0; y < m.tamanho; y++ {
			if m.modulos[y][x] == cor {
				corrida++
				if corrida == 5 {
					resultado += 3
				} else if corrida > 5 {
					resultado++
				}
			} else {
				m.historicoAdicionar(corrida, historico)
				if !cor {
					resultado += m.padroesLocalizador(historico) * 40
				}
				cor, corrida = m.modulos[y][x], 1
			}
		}
		resultado += m.terminarEContar(cor, corrida, historico) * 40
	}
	// regra 2: blocos 2×2 da mesma cor
	for y := 0; y < m.tamanho-1; y++ {
		for x := 0; x < m.tamanho-1; x++ {
			cor := m.modulos[y][x]
			if cor == m.modulos[y][x+1] && cor == m.modulos[y+1][x] && cor == m.modulos[y+1][x+1] {
				resultado += 3
			}
		}
	}
	// regra 4: proporção de módulos escuros perto de 50%
	escuros := 0
	for _, linha := range m.modulos {
		for _, v := range linha {
			if v {
				escuros++
			}
		}
	}
	total := m.tamanho * m.tamanho
	k := (abs(escuros*20-total*10)+total-1)/total - 1
	resultado += k * 10
	return resultado
}

func (m *matriz) historicoAdicionar(corrida int, historico []int) {
	if historico[0] == 0 {
		corrida += m.tamanho // zona de silêncio virtual
	}
	copy(historico[1:], historico[:6])
	historico[0] = corrida
}

func (m *matriz) padroesLocalizador(h []int) int {
	n := h[1]
	nucleo := n > 0 && h[2] == n && h[3] == n*3 && h[4] == n && h[5] == n
	conta := 0
	if nucleo && h[0] >= n*4 && h[6] >= n {
		conta++
	}
	if nucleo && h[6] >= n*4 && h[0] >= n {
		conta++
	}
	return conta
}

func (m *matriz) terminarEContar(cor bool, corrida int, historico []int) int {
	if cor {
		m.historicoAdicionar(corrida, historico)
		corrida = 0
	}
	corrida += m.tamanho
	m.historicoAdicionar(corrida, historico)
	return m.padroesLocalizador(historico)
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
