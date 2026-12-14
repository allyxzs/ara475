#!/usr/bin/env python3
"""Gera assets/logo.svg, demo.gif e print.png (820×460) a partir da
saída real de `./bin/ara475 demo --json` — a matriz desenhada é a que
o encoder gerou, módulo a módulo."""
import json
import os
import subprocess
import textwrap

from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(__file__), "..")
W, H = 820, 460
COBALTO = (23, 63, 110)
AZUL = (42, 109, 176)
AZUL_CLARO = (127, 178, 221)
CREME = (253, 250, 241)
REJUNTE = (179, 162, 132)
TERRACOTA = (201, 111, 46)
TINTA = (38, 49, 61)


def fonte(tamanho, negrito=False, serif=True):
    if serif:
        nome = "DejaVuSerif-Bold.ttf" if negrito else "DejaVuSerif.ttf"
    else:
        nome = "DejaVuSans-Bold.ttf" if negrito else "DejaVuSans.ttf"
    caminho = "/usr/share/fonts/truetype/dejavu/" + nome
    if os.path.exists(caminho):
        return ImageFont.truetype(caminho, tamanho)
    return ImageFont.load_default()


def demo():
    saida = subprocess.check_output(
        [os.path.join(RAIZ, "bin", "ara475"), "demo", "--json"], cwd=RAIZ)
    return json.loads(saida)


def motivo(d, cx, cy, r, tipo, cor=AZUL):
    if tipo == 0:  # losango com ponto
        d.polygon([(cx, cy - r), (cx + r, cy), (cx, cy + r), (cx - r, cy)],
                  outline=cor, width=3)
        d.ellipse([cx - 4, cy - 4, cx + 4, cy + 4], fill=COBALTO)
    elif tipo == 1:  # flor de quatro pétalas
        for dx, dy in [(0, -1), (1, 0), (0, 1), (-1, 0)]:
            ex, ey = cx + dx * r * 0.55, cy + dy * r * 0.55
            d.ellipse([ex - r * 0.42, ey - r * 0.42, ex + r * 0.42, ey + r * 0.42],
                      fill=cor)
        d.ellipse([cx - 4, cy - 4, cx + 4, cy + 4], fill=TERRACOTA)
    else:  # onda
        for linha in (-0.45, 0.1):
            pontos = []
            for i in range(25):
                x = cx - r + 2 * r * i / 24
                y = cy + linha * r + (r * 0.28) * (1 if (i // 6) % 2 == 0 else -1) * \
                    abs((i % 6) - 3) / 3
                pontos.append((x, y))
            d.line(pontos, fill=cor, width=3)


def parede(d):
    d.rectangle([0, 0, W, H], fill=(201, 189, 163))
    passo = 82
    for ty in range(0, H, passo):
        for tx in range(0, W, passo):
            tom = 246 + ((tx // passo + ty // passo) % 3) * 3
            d.rectangle([tx + 2, ty + 2, tx + passo - 3, ty + passo - 3],
                        fill=(tom, tom - 8, tom - 28))
            motivo(d, tx + passo // 2, ty + passo // 2, 22,
                   (tx // passo + 2 * (ty // passo)) % 3,
                   cor=(176, 198, 220))


def azulejo(d, caixa):
    x0, y0, x1, y1 = caixa
    d.rectangle([x0 + 4, y0 + 5, x1 + 4, y1 + 5], fill=(140, 124, 96))
    d.rectangle(caixa, fill=CREME, outline=(141, 127, 99), width=3)
    d.rectangle([x0 + 7, y0 + 7, x1 - 7, y1 - 7], outline=AZUL, width=2)


def desenhar_qr(d, matriz, x0, y0, lado, revelado=1.0):
    tam = len(matriz)
    d.rectangle([x0 - 6, y0 - 6, x0 + lado + 6, y0 + lado + 6],
                fill=(255, 255, 255), outline=AZUL, width=2)
    modulo = lado / (tam + 8)  # zona de silêncio de 4
    for y, linha in enumerate(matriz):
        for x, celula in enumerate(linha):
            if celula != "1":
                continue
            if (x + y) / (2 * tam) > revelado:
                continue
            px = x0 + (x + 4) * modulo
            py = y0 + (y + 4) * modulo
            d.rectangle([px, py, px + modulo + 0.6, py + modulo + 0.6],
                        fill=COBALTO)


def cena(rel, indice, revelado=1.0):
    img = Image.new("RGB", (W, H), (201, 189, 163))
    d = ImageDraw.Draw(img)
    parede(d)
    # placa do título
    azulejo(d, (36, 22, 784, 92))
    d.text((58, 34), "ARA 475 · AZULEJO", font=fonte(29, True), fill=COBALTO)
    d.text((58, 68), "gerador de QR Code local", font=fonte(14), fill=(92, 106, 120))
    slogan = "Pintado à mão, lido num instante."
    largura = d.textlength(slogan, font=fonte(17))
    d.text((762 - largura, 44), slogan, font=fonte(17), fill=(76, 90, 104))
    motivo(d, 430, 57, 15, 1)

    exemplos = rel["exemplos"]
    atual = exemplos[indice]
    # azulejo central com o QR
    azulejo(d, (36, 112, 336, 424))
    for cx, cy in [(62, 138), (310, 138), (62, 398), (310, 398)]:
        motivo(d, cx, cy, 13, 1)
    desenhar_qr(d, atual["matriz"], 76, 140, 220, revelado)
    legenda = "v%d-%s · %d×%d · máscara %d" % (
        atual["versao"], atual["nivel"], atual["tamanho"],
        atual["tamanho"], atual["mascara"])
    largura = d.textlength(legenda, font=fonte(15, True))
    d.text(((36 + 336 - largura) / 2, 384), legenda,
           font=fonte(15, True), fill=COBALTO)

    # painel dos quatro exemplos
    azulejo(d, (360, 112, 784, 424))
    d.text((384, 128), "Quatro azulejos da demo", font=fonte(19, True), fill=COBALTO)
    y = 160
    for i, ex in enumerate(exemplos):
        if i == indice:
            d.rectangle([378, y - 5, 766, y + 40], fill=COBALTO)
            cor, cor2 = CREME, AZUL_CLARO
        else:
            cor, cor2 = TINTA, (122, 106, 76)
        d.text((390, y), "%d. %s" % (i + 1, ex["rotulo"]),
               font=fonte(15.5, i == indice), fill=cor)
        detalhe = "versão %d-%s · máscara %d · %d módulos escuros" % (
            ex["versao"], ex["nivel"], ex["mascara"], ex["escuros"])
        d.text((390, y + 21), detalhe,
               font=fonte(12.5, False, serif=False), fill=cor2)
        y += 44
    # payload do exemplo atual, em mono
    payload = atual["payload"].replace("\r\n", " ⏎ ")
    d.rectangle([384, 340, 760, 408], fill=(255, 253, 246),
                outline=(157, 185, 212), width=1)
    linhas = textwrap.wrap(payload, width=54)[:4]
    for i, linha in enumerate(linhas):
        d.text((392, 346 + i * 15), linha,
               font=fonte(11.5, False, serif=False), fill=(51, 80, 110))
    return img


def logo(rel):
    matriz = rel["exemplos"][0]["matriz"]
    tam = len(matriz)
    lado = 240
    modulo = 150 / (tam + 8)
    partes = [
        '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 240 240" '
        'width="240" height="240" role="img" aria-label="Logo do ARA 475 Azulejo">',
        '<rect width="240" height="240" fill="#fdfaf1"/>',
        '<rect x="6" y="6" width="228" height="228" fill="none" '
        'stroke="#a99a7c" stroke-width="5"/>',
        '<rect x="16" y="16" width="208" height="208" fill="none" '
        'stroke="#2a6db0" stroke-width="2.5"/>',
    ]
    # flores nos cantos
    for cx, cy in [(36, 36), (204, 36), (36, 204), (204, 204)]:
        for dx, dy in [(0, -11), (11, 0), (0, 11), (-11, 0)]:
            partes.append(
                '<circle cx="%d" cy="%d" r="8" fill="#2a6db0"/>' % (cx + dx, cy + dy))
        partes.append('<circle cx="%d" cy="%d" r="4" fill="#c96f2e"/>' % (cx, cy))
    partes.append('<rect x="39" y="39" width="162" height="162" fill="#ffffff" '
                  'stroke="#2a6db0" stroke-width="2"/>')
    caminho = []
    for y, linha in enumerate(matriz):
        for x, celula in enumerate(linha):
            if celula == "1":
                px = 45 + (x + 4) * modulo
                py = 45 + (y + 4) * modulo
                caminho.append("M%.2f %.2fh%.2fv%.2fh-%.2fz" %
                               (px, py, modulo + 0.3, modulo + 0.3, modulo + 0.3))
    partes.append('<path d="%s" fill="#173f6e"/>' % "".join(caminho))
    partes.append("</svg>")
    return "\n".join(partes) + "\n"


def main():
    rel = demo()
    assets = os.path.join(RAIZ, "assets")
    os.makedirs(assets, exist_ok=True)
    with open(os.path.join(assets, "logo.svg"), "w", encoding="utf-8") as f:
        f.write(logo(rel))
    quadros = []
    for indice in range(len(rel["exemplos"])):
        for passo in range(7):
            quadros.append(cena(rel, indice, 0.12 + 0.88 * passo / 6))
        quadros.extend([cena(rel, indice, 1.0)] * 3)
    quadros[0].save(os.path.join(assets, "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=110, loop=0,
                    optimize=True)
    cena(rel, 2, 1.0).save(os.path.join(assets, "print.png"))
    print("assets gerados: logo.svg, demo.gif (%d quadros), print.png %dx%d"
          % (len(quadros), W, H))


if __name__ == "__main__":
    main()
