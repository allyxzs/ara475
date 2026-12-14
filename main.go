package main

// ARA 475 · Azulejo — gerador de QR Code 100% local.
// CLI: demo, gerar, serve, grafico, help.

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
)

const ajuda = `ARA 475 · Azulejo — gerador de QR Code local e privado
Pintado à mão, lido num instante.

Uso:
  ara475 demo [--json]                 quatro exemplos gerados na hora
  ara475 gerar [opções] [texto]        gera um QR (texto/URL por padrão)
  ara475 serve [--porta 4750]          parede de azulejos em 127.0.0.1:4750
  ara475 grafico [caminho]             regenera assets/grafico.svg
  ara475 help                          esta ajuda

gerar — tipos e campos:
  --tipo texto|wifi|pix|vcard          (padrão: texto)
  --nivel L|M|Q|H                      correção de erros (padrão: M)
  --mascara -1..7                      -1 = automática por penalidade
  --formato texto|svg|png|json         (padrão: texto, em blocos)
  --saida arquivo                      grava em arquivo em vez de imprimir
  --escala N                           pixels por módulo no PNG (padrão: 10)

  texto:  ara475 gerar "https://exemplo.br"
  wifi:   --ssid NOME --senha SENHA [--seguranca WPA|WEP|nopass] [--oculta]
  pix:    --chave CHAVE --nome NOME --cidade CIDADE [--valor 42.50]
          [--txid CODIGO] [--descricao TEXTO]
  vcard:  --nome NOME [--telefone FONE] [--email EMAIL] [--empresa EMPRESA]
          [--cargo CARGO] [--cidade CIDADE] [--url URL]

Tudo roda na sua máquina: nenhum payload sai daqui.
`

func main() {
	if err := executar(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "ara475:", err)
		os.Exit(1)
	}
}

func executar(args []string) error {
	if len(args) == 0 {
		fmt.Print(ajuda)
		return nil
	}
	switch args[0] {
	case "demo":
		return cmdDemo(args[1:])
	case "gerar":
		return cmdGerar(args[1:])
	case "serve":
		return cmdServe(args[1:])
	case "grafico":
		return cmdGrafico(args[1:])
	case "help", "-h", "--help", "ajuda":
		fmt.Print(ajuda)
		return nil
	}
	return fmt.Errorf("comando desconhecido %q (rode ara475 help)", args[0])
}

func cmdDemo(args []string) error {
	fs := flag.NewFlagSet("demo", flag.ContinueOnError)
	comoJSON := fs.Bool("json", false, "saída em JSON")
	if err := fs.Parse(args); err != nil {
		return err
	}
	rel, err := Demo()
	if err != nil {
		return err
	}
	if *comoJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(rel)
	}
	fmt.Print(TextoDemo(rel))
	return nil
}

func cmdGerar(args []string) error {
	fs := flag.NewFlagSet("gerar", flag.ContinueOnError)
	var p Pedido
	var mascara, escala int
	var formato, saida string
	fs.StringVar(&p.Tipo, "tipo", "texto", "")
	fs.StringVar(&p.Nivel, "nivel", "M", "")
	fs.StringVar(&formato, "formato", "texto", "")
	fs.StringVar(&saida, "saida", "", "")
	fs.IntVar(&mascara, "mascara", -1, "")
	fs.IntVar(&escala, "escala", 10, "")
	fs.StringVar(&p.SSID, "ssid", "", "")
	fs.StringVar(&p.Senha, "senha", "", "")
	fs.StringVar(&p.Seguranca, "seguranca", "WPA", "")
	fs.BoolVar(&p.Oculta, "oculta", false, "")
	fs.StringVar(&p.Chave, "chave", "", "")
	fs.StringVar(&p.Nome, "nome", "", "")
	fs.StringVar(&p.Cidade, "cidade", "", "")
	fs.Float64Var(&p.Valor, "valor", 0, "")
	fs.StringVar(&p.TxID, "txid", "", "")
	fs.StringVar(&p.Descricao, "descricao", "", "")
	fs.StringVar(&p.Telefone, "telefone", "", "")
	fs.StringVar(&p.Email, "email", "", "")
	fs.StringVar(&p.Empresa, "empresa", "", "")
	fs.StringVar(&p.Cargo, "cargo", "", "")
	fs.StringVar(&p.URL, "url", "", "")
	fs.StringVar(&p.Texto, "texto", "", "")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if p.Texto == "" && fs.NArg() > 0 {
		p.Texto = strings.Join(fs.Args(), " ")
	}
	payload, err := MontarPayload(p)
	if err != nil {
		return err
	}
	nivel, err := ParseNivel(p.Nivel)
	if err != nil {
		return err
	}
	codigo, err := Gerar(payload, nivel, mascara)
	if err != nil {
		return err
	}
	var conteudo []byte
	switch strings.ToLower(formato) {
	case "texto":
		conteudo = []byte(fmt.Sprintf("payload: %s\nversão %d-%s · %d×%d módulos · máscara %d · penalidade %d\n%s",
			strings.ReplaceAll(payload, "\r\n", " ⏎ "), codigo.Versao, codigo.Nivel,
			codigo.Tamanho, codigo.Tamanho, codigo.Mascara, codigo.Penalidade, codigo.Texto()))
	case "svg":
		conteudo = []byte(codigo.SVG())
	case "png":
		conteudo, err = codigo.PNG(escala)
		if err != nil {
			return err
		}
	case "json":
		conteudo, err = json.MarshalIndent(respostaDe(codigo), "", "  ")
		if err != nil {
			return err
		}
		conteudo = append(conteudo, '\n')
	default:
		return fmt.Errorf("formato desconhecido %q (use texto, svg, png ou json)", formato)
	}
	if saida != "" {
		if err := os.WriteFile(saida, conteudo, 0o644); err != nil {
			return err
		}
		fmt.Fprintf(os.Stderr, "gravado em %s (versão %d-%s, máscara %d, %d bytes)\n",
			saida, codigo.Versao, codigo.Nivel, codigo.Mascara, len(conteudo))
		return nil
	}
	_, err = os.Stdout.Write(conteudo)
	return err
}

func cmdGrafico(args []string) error {
	caminho := "assets/grafico.svg"
	if len(args) > 0 {
		caminho = args[0]
	}
	if err := os.WriteFile(caminho, []byte(gerarGrafico()), 0o644); err != nil {
		return err
	}
	fmt.Println("gráfico gravado em", caminho)
	return nil
}
