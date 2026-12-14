package main

// Saídas do QR: SVG (caminho único de quadradinhos), PNG pela
// image/png da stdlib e texto em blocos para o terminal.

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"strings"
)

const (
	corEscuraPadrao = "#173f6e" // azul-cobalto de azulejo, escuro o bastante p/ leitura
	corClaraPadrao  = "#ffffff"
	zonaSilencio    = 4 // módulos de margem, como manda a norma
)

// SVG devolve o QR como SVG autônomo, com zona de silêncio de 4 módulos.
func (c *Codigo) SVG() string {
	return c.svgCores(corEscuraPadrao, corClaraPadrao)
}

func (c *Codigo) svgCores(escura, clara string) string {
	lado := c.Tamanho + 2*zonaSilencio
	var caminho strings.Builder
	for y := 0; y < c.Tamanho; y++ {
		for x := 0; x < c.Tamanho; x++ {
			if c.Modulos[y][x] {
				fmt.Fprintf(&caminho, "M%d %dh1v1h-1z", x+zonaSilencio, y+zonaSilencio)
			}
		}
	}
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" width="%d" height="%d" shape-rendering="crispEdges" role="img" aria-label="QR Code versão %d nível %s">`+
		`<rect width="%d" height="%d" fill="%s"/><path d="%s" fill="%s"/></svg>`,
		lado, lado, lado*10, lado*10, c.Versao, c.Nivel, lado, lado, clara, caminho.String(), escura) + "\n"
}

// PNG devolve o QR em PNG; escala é o tamanho de cada módulo em pixels.
func (c *Codigo) PNG(escala int) ([]byte, error) {
	if escala < 1 || escala > 100 {
		return nil, fmt.Errorf("escala do PNG inválida %d (use 1–100 pixels por módulo)", escala)
	}
	lado := (c.Tamanho + 2*zonaSilencio) * escala
	img := image.NewRGBA(image.Rect(0, 0, lado, lado))
	escura := color.RGBA{0x17, 0x3f, 0x6e, 0xff}
	clara := color.RGBA{0xff, 0xff, 0xff, 0xff}
	for y := 0; y < lado; y++ {
		for x := 0; x < lado; x++ {
			img.Set(x, y, clara)
		}
	}
	for y := 0; y < c.Tamanho; y++ {
		for x := 0; x < c.Tamanho; x++ {
			if !c.Modulos[y][x] {
				continue
			}
			for dy := 0; dy < escala; dy++ {
				for dx := 0; dx < escala; dx++ {
					img.Set((x+zonaSilencio)*escala+dx, (y+zonaSilencio)*escala+dy, escura)
				}
			}
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Texto devolve o QR em blocos Unicode (dois módulos verticais por
// caractere), já com a zona de silêncio — legível no terminal.
func (c *Codigo) Texto() string {
	lado := c.Tamanho + 2*zonaSilencio
	escuro := func(x, y int) bool {
		x -= zonaSilencio
		y -= zonaSilencio
		if x < 0 || y < 0 || x >= c.Tamanho || y >= c.Tamanho {
			return false
		}
		return c.Modulos[y][x]
	}
	var sb strings.Builder
	for y := 0; y < lado; y += 2 {
		for x := 0; x < lado; x++ {
			cima, baixo := escuro(x, y), escuro(x, y+1)
			switch {
			case cima && baixo:
				sb.WriteRune('█')
			case cima:
				sb.WriteRune('▀')
			case baixo:
				sb.WriteRune('▄')
			default:
				sb.WriteRune(' ')
			}
		}
		sb.WriteByte('\n')
	}
	return sb.String()
}
