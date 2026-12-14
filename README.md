# ARA 475 · Azulejo

![ARA 475 Azulejo em ação: os quatro QR da demo sendo assentados na parede de azulejos](assets/demo.gif)

![Logo do ARA 475](assets/logo.svg)

**Pintado à mão, lido num instante.**

O Azulejo é o agente especialista da família ARA 4xx que **gera QR Codes de verdade sem mandar nada para a nuvem** — encoder próprio em Go, só stdlib: modo byte, versões 1–40, Reed–Solomon sobre GF(256), entrelaçamento de blocos, as 8 máscaras disputando pelas quatro regras de penalidade da norma e as informações de formato e versão com BCH. É para quem precisa do QR do Wi-Fi da loja, do Pix da feira ou do cartão de visita — e não quer entregar a senha, a chave ou o telefone a um site gerador qualquer.

## O que ele pinta

Quatro tipos de payload, montados e escapados do jeito que os leitores esperam:

- **Texto / URL** — qualquer texto UTF-8, do recado ao link.
- **Wi-Fi** — `WIFI:T:WPA;S:…;P:…;;` com escape de `\ ; , : "` no SSID e na senha, rede oculta (`H:true`) e rede aberta (`nopass`).
- **Pix copia-e-cola** — payload EMV completo (campos 00/26/52/53/54/58/59/60/62/63), nome e cidade normalizados sem acento e cortados nos limites do manual (25/15), txid validado e **CRC16-CCITT** fechando a conta.
- **Contato vCard 3.0** — nome, telefone, e-mail, empresa, cargo, cidade e URL, com escape de `, ; \` e quebra de linha e **dobra de linhas em 75 octetos** sem partir caractere UTF-8.

E quatro saídas: **SVG** (um caminho só de quadradinhos, zona de silêncio de 4 módulos), **PNG** pela `image/png` da stdlib, **blocos Unicode** para ler no terminal e **JSON** com matriz, versão, máscara e as penalidades das 8 máscaras. Níveis de correção **L/M/Q/H** (~7/15/25/30%) e máscara automática ou forçada (`--mascara 0..7`).

## Demo (quatro azulejos embutidos)

```sh
./bin/ara475 demo
```

A demo gera, na hora e sempre com os mesmos números, uma URL, um Wi-Fi com senha cheia de separadores, um Pix de R$ 42,50 e um vCard:

```text
1. URL da oficina [texto]
   payload: https://exemplo.br/azulejo
   versão 2-M · 25×25 módulos · máscara 3 · penalidade 1213 · 338 módulos escuros
2. Wi-Fi da casa (senha com ; e :) [wifi]
   payload: WIFI:T:WPA;S:Casa\;Azul\:5G;P:azulejo\;2026;;
   versão 4-M · 33×33 módulos · máscara 6 · penalidade 1399 · 599 módulos escuros
3. Pix de R$ 42,50 [pix]
   payload: 00020126580014BR.GOV.BCB.PIX0136123e4567-e89b-12d3-a456-426655440000520400005303986540542.505802BR5913FULANO DE TAL6008BRASILIA62140510AZULEJO47563048BBA
   versão 9-M · 53×53 módulos · máscara 2 · penalidade 2362 · 1368 módulos escuros
4. Contato da ceramista [vcard]
   versão 11-M · 61×61 módulos · máscara 5 · penalidade 3079 · 1945 módulos escuros
```

Repare no CRC do Pix terminando em `63048BBA` e nos `\;`/`\:` do Wi-Fi: é o escape que faz o celular entrar na rede certa em vez de ler a senha pela metade. O primeiro azulejo ainda sai desenhado em blocos no terminal.

![Print da parede de azulejos com o QR do Pix assentado e os quatro exemplos](assets/print.png)

![Gráfico de quantos bytes cabem por versão e nível de correção](assets/grafico.svg)

## Como rodar

Pré-requisito: Go 1.22+ (stdlib apenas, `go.mod` sem dependências). O lançador compila o binário na primeira chamada.

```sh
./bin/ara475 demo                                  # quatro exemplos gerados na hora
./bin/ara475 demo --json                           # idem, em JSON (matriz incluída)
./bin/ara475 gerar "https://exemplo.br"            # QR em blocos no terminal
./bin/ara475 gerar --formato svg --saida qr.svg "https://exemplo.br"
./bin/ara475 gerar --formato png --escala 12 --saida qr.png "https://exemplo.br"
./bin/ara475 gerar --tipo wifi --ssid "Casa;Azul:5G" --senha "azulejo;2026"
./bin/ara475 gerar --tipo pix --chave maria@exemplo.br --nome Maria \
    --cidade "São Paulo" --valor 10 --formato json
./bin/ara475 gerar --tipo vcard --nivel H --nome "Maria do Carmo Silva" \
    --telefone "+55 11 98765-4321" --email maria@exemplo.br
./bin/ara475 serve                                 # parede de azulejos em 127.0.0.1:4750
./bin/ara475 grafico assets/grafico.svg            # regenera o gráfico (byte a byte)
./bin/ara475 help
```

O Pix do exemplo acima sai assim (conferido): payload `00020126380014BR.GOV.BCB.PIX0116maria@exemplo.br520400005303986540510.005802BR5905MARIA6009SAO PAULO62070503***63040CD1`, versão **7-M**, máscara **2**, penalidade **1867**, 119 dos 122 bytes da versão ocupados. Mais comandos prontos em [`exemplo/comandos.txt`](exemplo/comandos.txt).

Também há `make test`, `make demo`, `make serve`, `make grafico`, `make check` e `make assets` (este último regenera GIF/print/logo via Pillow, a partir da saída real da demo).

## A parede de azulejos (web)

`./bin/ara475 serve` sobe a interface **só em `127.0.0.1:4750`**, 100% offline (sem CDN, sem fontes externas): uma **parede de azulejos portugueses** com rejunte bege, faiança creme e motivos pintados à mão em SVG — losangos, flores de quatro pétalas e ondas em azul-cobalto. O QR é o **azulejo central**, emoldurado com flores nos cantos; ao lado, os quatro tipos são azulejinhos que acendem em cobalto, o nível de correção é terracota e o botão é **“Assentar azulejo”**. Abaixo do QR, as **penalidades das 8 máscaras** aparecem como mini-azulejos, com a vencedora em cobalto — dá para ver a disputa que o encoder fez. O payload exato fica escrito num azulejo próprio, os quatro exemplos da demo assentam com um clique e os botões baixam SVG/PNG.

API JSON:

| Rota | Método | O que faz |
| --- | --- | --- |
| `/` | GET | a parede de azulejos |
| `/api/saude` | GET | `{"ok":true,"agente":"ARA 475 Azulejo","porta":4750}` |
| `/api/demo` | GET | os quatro exemplos com matriz |
| `/api/gerar` | POST | `{"tipo":"pix","chave":"…","nome":"…","cidade":"…","valor":10}` → payload, versão, máscara, penalidades, matriz e SVG |
| `/api/qr.svg?texto=…&nivel=M` | GET | o QR pronto em SVG (download) |
| `/api/qr.png?texto=…&nivel=M&escala=10` | GET | o QR pronto em PNG (download) |

Erros seguem o padrão da família: 400 para pedido inválido (com a explicação em português), 404 para rota desconhecida, 405 para método errado.

## Por dentro do encoder

1. **Bits**: indicador de modo byte (`0100`), contagem (8 bits nas versões 1–9, 16 nas demais), os bytes UTF-8, terminador, alinhamento e enchimento `EC 11` alternado.
2. **Reed–Solomon** sobre GF(256) com polinômio primitivo `0x11D`: cada bloco ganha seus codewords de correção e os blocos são **entrelaçados** (dados primeiro, correção depois), para um arranhão se espalhar em vez de apagar um bloco só.
3. **Matriz**: localizadores, sincronismo, alinhamento (posições calculadas), módulo escuro fixo, informação de formato e — da versão 7 em diante — de versão, ambas com BCH; os dados entram em zigue-zague a partir do canto inferior direito, pulando a coluna 6.
4. **Máscara**: as 8 são aplicadas e pontuadas pelas quatro regras (corridas ≥ 5, blocos 2×2, padrão tipo localizador com zona clara, proporção de escuros); vence a menor penalidade, e a tabela inteira vai na resposta JSON.

Capacidades do modo byte que a suíte trava contra a tabela da norma: v1 = 17/14/11/7 bytes (L/M/Q/H), v10 = 271/213/151/119, v20 = 858/666/482/382, v40 = **2953/2331/1663/1273**.

## Testes

```sh
make test    # go vet + go test
make check   # testes + gráfico byte a byte + demo
```

São **27 testes**. Os que seguram o encoder:

- **Matriz de referência**: `HELLO WORLD` em 1-Q sai módulo a módulo igual à matriz esperada (máscara 7, penalidade 1027, 230 escuros), conferida contra implementação independente; bits de formato e de versão batem com a tabela da norma (`L`/máscara 0 = `111011111000100`; versão 7 = `000111110010010100`).
- **Ida e volta**: a suíte lê a matriz de volta — desfaz a máscara, segue o zigue-zague, desentrelaça, exige **resto Reed–Solomon zero em cada bloco** e recupera o payload — para as **40 versões × 4 níveis cheios até a capacidade**, além de payloads de 1 byte ao teto absoluto de 2953.
- **Âncoras conhecidas**: capacidades tabeladas, polinômio gerador de grau 7/10, codewords de `HELLO WORLD`, CRC16 com valor de conferência (`"123456789"` → `0x29B1`).
- **Payloads**: escape de Wi-Fi/vCard caractere a caractere, estrutura EMV do Pix relida campo a campo com CRC recalculado, dobra do vCard desfeita sem perda.
- **Web e saídas**: API 200/400/404/405, página sem recurso externo, SVG com um quadradinho por módulo escuro, PNG com zona de silêncio branca e localizador cobalto, demo determinística e gráfico byte a byte.

## Estrutura

```text
bin/ara475            lançador (compila na primeira chamada)
qr.go                 encoder: GF(256), Reed–Solomon, matriz, máscaras, penalidades
payload.go            texto/Wi-Fi/Pix (EMV+CRC16)/vCard
render.go             saídas SVG, PNG e blocos no terminal
demo.go               quatro exemplos determinísticos
grafico.go            gráfico de capacidades (SVG gerado pelo código)
main.go               CLI demo/gerar/serve/grafico/help
web.go                API JSON em 127.0.0.1:4750
pagina.go             parede de azulejos (HTML/CSS/JS offline)
qr_test.go            referência, ida e volta 40×4, âncoras, demo, gráfico
payload_test.go       Wi-Fi, Pix/EMV/CRC16, vCard
web_test.go           página, API e downloads
tools/make_assets.py  logo.svg, demo.gif e print.png da saída real da demo
exemplo/comandos.txt  comandos prontos dos quatro tipos
assets/               demo.gif, print.png, logo.svg, grafico.svg
```

## Limitações honestas

- **Só modo byte**: sem os modos numérico/alfanumérico/kanji nem ECI. Para texto comum isso é o certo (UTF-8 direto), mas um número puro de 100 dígitos ocupa mais módulos do que ocuparia no modo numérico.
- **Pix estático** (copia-e-cola): sem payload dinâmico de PSP, sem cobrança com vencimento/juros; a chave não é validada contra o DICT — confira a chave antes de imprimir.
- **vCard 3.0** sem foto nem endereço completo (só cidade); leitores antigos podem ignorar `TITLE`/`ORG`.
- A cor cobalto (`#173f6e`) sobre branco lê bem em tela e papel; para impressão pequena ou superfície curva, prefira nível **Q/H** e não encolha a zona de silêncio.
- O servidor é para uso local de uma pessoa: sem autenticação, porque só escuta em `127.0.0.1` — não exponha a porta.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE). Família ARA 4xx: ferramentas de dev locais e privadas, uma por número.
