package main

// Gráfico SVG gerado pelo próprio código: capacidade em bytes do modo
// byte por versão e nível, com os quatro exemplos da demo marcados.
// Saída determinística, conferida byte a byte no CI.

import (
	"fmt"
	"math"
	"strings"
)

func gerarGrafico() string {
	versoes := []int{1, 2, 3, 5, 7, 10, 15, 20, 30, 40}
	niveis := []Nivel{NivelL, NivelM, NivelQ, NivelH}
	cores := []string{"#7fb2dd", "#2a6db0", "#173f6e", "#c96f2e"}
	const (
		largura, altura = 880, 460
		margemEsq       = 70
		margemDir       = 30
		margemTopo      = 86
		margemBase      = 64
	)
	areaL := largura - margemEsq - margemDir
	areaA := altura - margemTopo - margemBase
	maximo := CapacidadeBytes(40, NivelL) // 2953
	escalaY := func(v int) float64 {
		// raiz quadrada: a versão 40 não esmaga as pequenas
		return float64(areaA) * math.Sqrt(float64(v)/float64(maximo))
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" width="%d" height="%d" font-family="Georgia, 'Times New Roman', serif">`+"\n", largura, altura, largura, altura)
	sb.WriteString(`<rect width="880" height="460" fill="#f4ecd9"/>` + "\n")
	// fileira de azulejinhos no topo
	for x := 0; x < largura; x += 44 {
		fmt.Fprintf(&sb, `<g transform="translate(%d 0)"><rect width="44" height="44" fill="#fdfaf2" stroke="#d8cfc0"/><path d="M22 6 L38 22 L22 38 L6 22 Z" fill="none" stroke="#2a6db0" stroke-width="2"/><circle cx="22" cy="22" r="4" fill="#173f6e"/></g>`+"\n", x)
	}
	sb.WriteString(`<text x="70" y="74" font-size="21" fill="#173f6e" font-weight="bold">Quantos bytes cabem num azulejo?</text>` + "\n")
	// grade horizontal
	for _, v := range []int{10, 50, 100, 250, 500, 1000, 2000, 2953} {
		y := float64(margemTopo+areaA) - escalaY(v)
		fmt.Fprintf(&sb, `<line x1="%d" y1="%.1f" x2="%d" y2="%.1f" stroke="#ddd2ba" stroke-width="1"/><text x="%d" y="%.1f" font-size="11" fill="#6b5d43" text-anchor="end">%d</text>`+"\n",
			margemEsq, y, largura-margemDir, y, margemEsq-8, y+4, v)
	}
	grupoL := float64(areaL) / float64(len(versoes))
	barraL := grupoL / 5
	for gi, versao := range versoes {
		baseX := float64(margemEsq) + float64(gi)*grupoL + barraL/2
		for ni, nivel := range niveis {
			cap := CapacidadeBytes(versao, nivel)
			h := escalaY(cap)
			x := baseX + float64(ni)*barraL
			y := float64(margemTopo+areaA) - h
			fmt.Fprintf(&sb, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s"><title>versão %d-%s: %d bytes</title></rect>`+"\n",
				x, y, barraL-2, h, cores[ni], versao, nivel, cap)
		}
		fmt.Fprintf(&sb, `<text x="%.1f" y="%d" font-size="12" fill="#173f6e" text-anchor="middle">v%d</text>`+"\n",
			baseX+2*barraL, altura-margemBase+20, versao)
	}
	// legenda
	for ni, nivel := range niveis {
		x := margemEsq + ni*150
		fmt.Fprintf(&sb, `<rect x="%d" y="%d" width="14" height="14" fill="%s"/><text x="%d" y="%d" font-size="12" fill="#33302a">nível %s</text>`+"\n",
			x, altura-28, cores[ni], x+20, altura-16, nivel.Descricao())
	}
	// exemplos da demo
	if rel, err := Demo(); err == nil {
		var marcas []string
		for _, ex := range rel.Exemplos {
			marcas = append(marcas, fmt.Sprintf("%s: v%d (%d bytes)", ex.Tipo, ex.Versao, len([]byte(ex.Payload))))
		}
		fmt.Fprintf(&sb, `<text x="%d" y="%d" font-size="11.5" fill="#6b5d43" text-anchor="end">demo — %s</text>`+"\n",
			largura-margemDir, 74, strings.Join(marcas, " · "))
	}
	fmt.Fprintf(&sb, `<text x="%d" y="442" font-size="11" fill="#6b5d43" text-anchor="end">eixo em raiz quadrada · modo byte</text>`+"\n", largura-margemDir)
	sb.WriteString("</svg>\n")
	return sb.String()
}
