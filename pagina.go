package main

// A parede de azulejos portugueses: rejunte, azulejos de faiança
// pintados à mão (SVG desenhado aqui, sem CDN nem fontes externas),
// o QR como azulejo central e o formulário nos azulejos ao lado.

const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 475 · Azulejo — gerador de QR Code local</title>
<style>
  * { box-sizing: border-box; }
  body {
    margin: 0; padding: 26px 18px 40px;
    font-family: Georgia, "Palatino Linotype", "Book Antiqua", serif;
    color: #26313d;
    /* a parede: rejunte bege e o brilho desigual da faiança */
    background-color: #c9bda3;
    background-image:
      radial-gradient(circle at 22% 18%, rgba(255,255,255,.20), transparent 46%),
      radial-gradient(circle at 78% 82%, rgba(120,96,58,.16), transparent 50%),
      repeating-linear-gradient(0deg, transparent 0 90px, #b3a284 90px 94px),
      repeating-linear-gradient(90deg, transparent 0 90px, #b3a284 90px 94px),
      linear-gradient(135deg, #d6c9ab, #bfb091);
  }
  .parede { max-width: 1060px; margin: 0 auto; }
  .azulejo {
    background:
      radial-gradient(circle at 30% 22%, rgba(255,255,255,.75), transparent 55%),
      linear-gradient(160deg, #fdfaf1, #f3ecd9);
    border: 3px solid #a99a7c;
    outline: 1px solid #8d7f63;
    box-shadow: inset 0 0 0 6px #fdfaf1, inset 0 0 0 8px #2a6db0,
                0 5px 14px rgba(60,48,25,.35);
    padding: 20px 22px;
  }
  header.azulejo { text-align: center; padding: 18px 22px 14px; position: relative; }
  header h1 { margin: 0; font-size: 34px; letter-spacing: .06em; color: #173f6e; font-variant: small-caps; }
  header h1 .num { color: #c96f2e; }
  header p.slogan { margin: 4px 0 2px; font-style: italic; color: #4c5a68; font-size: 17px; }
  header p.local { margin: 0; font-size: 12.5px; letter-spacing: .14em; text-transform: uppercase; color: #7a6a4c; }
  .filete { display: flex; justify-content: center; gap: 10px; margin: 10px 0 2px; }
  .filete svg { width: 26px; height: 26px; }
  main { display: grid; grid-template-columns: minmax(320px, 470px) 1fr; gap: 22px; margin-top: 22px; align-items: start; }
  @media (max-width: 820px) { main { grid-template-columns: 1fr; } }

  /* o azulejo central, com o QR pintado */
  .central { text-align: center; position: relative; padding: 30px 30px 18px; }
  .central .canto { position: absolute; width: 54px; height: 54px; opacity: .92; }
  .canto.tl { top: 10px; left: 10px; } .canto.tr { top: 10px; right: 10px; transform: scaleX(-1); }
  .canto.bl { bottom: 10px; left: 10px; transform: scaleY(-1); }
  .canto.br { bottom: 10px; right: 10px; transform: scale(-1,-1); }
  #qr { width: min(100%, 380px); aspect-ratio: 1; margin: 6px auto 4px; background: #fff;
        border: 2px solid #2a6db0; box-shadow: 0 2px 8px rgba(23,63,110,.25); }
  #qr svg { width: 100%; height: 100%; display: block; }
  .legenda { font-size: 14.5px; color: #33506e; margin: 8px 0 2px; }
  .legenda b { color: #173f6e; }
  .baixar { display: flex; gap: 10px; justify-content: center; margin-top: 10px; }
  .baixar a {
    font: inherit; font-size: 14px; text-decoration: none; color: #173f6e;
    border: 2px solid #2a6db0; background: #eef4fb; padding: 6px 14px;
    box-shadow: 2px 2px 0 #2a6db0;
  }
  .baixar a:hover { background: #dcebf8; }
  .mascaras { display: flex; gap: 6px; justify-content: center; margin-top: 14px; flex-wrap: wrap; }
  .mascaras span {
    width: 44px; padding: 4px 0 3px; font-size: 11px; line-height: 1.25; color: #5a6a78;
    background: #f7f1de; border: 1.5px solid #b9a888;
  }
  .mascaras span b { display: block; font-size: 14px; color: #33506e; }
  .mascaras span.escolhida { background: #173f6e; border-color: #173f6e; color: #cfe2f2; }
  .mascaras span.escolhida b { color: #fff; }
  .rotulo-mini { font-size: 11px; letter-spacing: .16em; text-transform: uppercase; color: #7a6a4c; margin: 14px 0 0; }

  /* formulário nos azulejos ao lado */
  .tipos { display: grid; grid-template-columns: repeat(4, 1fr); gap: 10px; margin-bottom: 16px; }
  .tipos button {
    font: inherit; cursor: pointer; padding: 10px 2px 8px; font-size: 13.5px; color: #33506e;
    background: linear-gradient(160deg, #fdfaf1, #f1e8d2);
    border: 2.5px solid #a99a7c; box-shadow: inset 0 0 0 3px #fdfaf1, inset 0 0 0 4.5px #9db9d4;
  }
  .tipos button svg { width: 30px; height: 30px; display: block; margin: 0 auto 4px; }
  .tipos button.ativo { background: linear-gradient(160deg, #2a6db0, #173f6e); color: #eaf2fa;
                         border-color: #173f6e; box-shadow: inset 0 0 0 3px #173f6e, inset 0 0 0 4.5px #7fb2dd; }
  .tipos button.ativo svg * { stroke: #eaf2fa; }
  .tipos button.ativo svg .preenche { fill: #eaf2fa; }
  label { display: block; font-size: 13px; letter-spacing: .05em; color: #4c5a68; margin: 12px 0 4px; }
  input, select, textarea {
    width: 100%; font: inherit; font-size: 15.5px; color: #26313d;
    background: #fffdf6; border: 1.5px solid #b9a888; border-bottom: 2.5px solid #2a6db0;
    padding: 8px 10px; border-radius: 0;
  }
  input:focus, select:focus, textarea:focus { outline: 2px solid #7fb2dd; outline-offset: 1px; }
  .duas { display: grid; grid-template-columns: 1fr 1fr; gap: 14px; }
  .oculto { display: none; }
  .niveis { display: flex; gap: 8px; margin-top: 4px; }
  .niveis button {
    font: inherit; flex: 1; cursor: pointer; padding: 7px 0; font-size: 14px; color: #33506e;
    background: #f7f1de; border: 2px solid #b9a888;
  }
  .niveis button.ativo { background: #c96f2e; border-color: #a85a22; color: #fff7ec; font-weight: bold; }
  .assentar {
    font: inherit; width: 100%; margin-top: 18px; cursor: pointer;
    font-size: 18px; letter-spacing: .04em; padding: 12px;
    color: #fdfaf1; background: linear-gradient(180deg, #2a6db0, #173f6e);
    border: 2.5px solid #102c4e; box-shadow: 3px 3px 0 rgba(16,44,78,.55);
  }
  .assentar:active { transform: translate(2px, 2px); box-shadow: 1px 1px 0 rgba(16,44,78,.55); }
  #erro {
    display: none; margin-top: 14px; padding: 10px 12px; font-size: 14.5px;
    color: #7c2d12; background: #fbe9dd; border: 2px solid #c96f2e;
  }
  .payload { margin-top: 22px; }
  .payload code {
    display: block; font-family: ui-monospace, "DejaVu Sans Mono", monospace;
    font-size: 12.5px; line-height: 1.55; word-break: break-all; white-space: pre-wrap;
    color: #33506e; background: #fffdf6; border: 1.5px dashed #9db9d4; padding: 10px 12px;
  }
  .exemplos { margin-top: 22px; }
  .exemplos .grade { display: grid; grid-template-columns: repeat(auto-fit, minmax(180px, 1fr)); gap: 12px; margin-top: 10px; }
  .exemplos button {
    font: inherit; text-align: left; cursor: pointer; padding: 12px 14px; font-size: 14.5px; color: #33506e;
    background: linear-gradient(160deg, #fdfaf1, #f3ecd9);
    border: 2.5px solid #a99a7c; box-shadow: inset 0 0 0 3px #fdfaf1, inset 0 0 0 4.5px #9db9d4;
  }
  .exemplos button:hover { border-color: #2a6db0; }
  .exemplos button small { display: block; color: #7a6a4c; font-size: 12.5px; margin-top: 2px; }
  h2 { margin: 0; font-size: 19px; color: #173f6e; font-variant: small-caps; letter-spacing: .05em; }
  footer { text-align: center; margin-top: 26px; font-size: 13px; color: #5d4f36; }
  footer .filete svg { width: 22px; height: 22px; }
</style>
</head>
<body>
<div class="parede">
  <header class="azulejo">
    <h1>ARA <span class="num">475</span> · Azulejo</h1>
    <p class="slogan">Pintado à mão, lido num instante.</p>
    <div class="filete" aria-hidden="true">
      <svg viewBox="0 0 40 40"><path d="M20 3 L37 20 L20 37 L3 20 Z" fill="none" stroke="#2a6db0" stroke-width="2.5"/><circle cx="20" cy="20" r="4.5" fill="#173f6e"/></svg>
      <svg viewBox="0 0 40 40"><path d="M20 4 C26 12 26 16 20 20 C14 16 14 12 20 4 Z M36 20 C28 26 24 26 20 20 C24 14 28 14 36 20 Z M20 36 C14 28 14 24 20 20 C26 24 26 28 20 36 Z M4 20 C12 14 16 14 20 20 C16 26 12 26 4 20 Z" fill="#2a6db0"/></svg>
      <svg viewBox="0 0 40 40"><path d="M20 3 L37 20 L20 37 L3 20 Z" fill="none" stroke="#2a6db0" stroke-width="2.5"/><circle cx="20" cy="20" r="4.5" fill="#c96f2e"/></svg>
    </div>
    <p class="local">Gerador de QR Code · 100% local · 127.0.0.1:4750 · nada sai desta máquina</p>
  </header>

  <main>
    <section class="azulejo central" aria-label="QR Code gerado">
      <svg class="canto tl" viewBox="0 0 60 60" aria-hidden="true"><path d="M4 56 V22 Q4 4 22 4 H56" fill="none" stroke="#2a6db0" stroke-width="3"/><path d="M14 56 V28 Q14 14 28 14 H56" fill="none" stroke="#7fb2dd" stroke-width="2"/><circle cx="14" cy="14" r="4" fill="#c96f2e"/><path d="M30 30 c6-8 14-8 18-2 c-6 6-14 6-18 2Z" fill="#2a6db0"/></svg>
      <svg class="canto tr" viewBox="0 0 60 60" aria-hidden="true"><path d="M4 56 V22 Q4 4 22 4 H56" fill="none" stroke="#2a6db0" stroke-width="3"/><path d="M14 56 V28 Q14 14 28 14 H56" fill="none" stroke="#7fb2dd" stroke-width="2"/><circle cx="14" cy="14" r="4" fill="#c96f2e"/><path d="M30 30 c6-8 14-8 18-2 c-6 6-14 6-18 2Z" fill="#2a6db0"/></svg>
      <svg class="canto bl" viewBox="0 0 60 60" aria-hidden="true"><path d="M4 56 V22 Q4 4 22 4 H56" fill="none" stroke="#2a6db0" stroke-width="3"/><path d="M14 56 V28 Q14 14 28 14 H56" fill="none" stroke="#7fb2dd" stroke-width="2"/><circle cx="14" cy="14" r="4" fill="#c96f2e"/><path d="M30 30 c6-8 14-8 18-2 c-6 6-14 6-18 2Z" fill="#2a6db0"/></svg>
      <svg class="canto br" viewBox="0 0 60 60" aria-hidden="true"><path d="M4 56 V22 Q4 4 22 4 H56" fill="none" stroke="#2a6db0" stroke-width="3"/><path d="M14 56 V28 Q14 14 28 14 H56" fill="none" stroke="#7fb2dd" stroke-width="2"/><circle cx="14" cy="14" r="4" fill="#c96f2e"/><path d="M30 30 c6-8 14-8 18-2 c-6 6-14 6-18 2Z" fill="#2a6db0"/></svg>
      <div id="qr" role="img" aria-label="Azulejo central com o QR Code"></div>
      <p class="legenda" id="legenda">a assentar o primeiro azulejo…</p>
      <div class="baixar">
        <a id="baixar-svg" href="#" download="ara475-qr.svg">Baixar SVG</a>
        <a id="baixar-png" href="#" download="ara475-qr.png">Baixar PNG</a>
      </div>
      <p class="rotulo-mini">Penalidade de cada máscara (menor vence)</p>
      <div class="mascaras" id="mascaras"></div>
    </section>

    <section class="azulejo" aria-label="Formulário do QR">
      <h2>O que vai pintado?</h2>
      <div class="tipos" role="tablist">
        <button type="button" data-tipo="texto" class="ativo">
          <svg viewBox="0 0 40 40"><path d="M16 24 a7 7 0 0 1 0-10 l5-5 a7 7 0 1 1 10 10 l-2.5 2.5 M24 16 a7 7 0 0 1 0 10 l-5 5 a7 7 0 1 1-10-10 L11.5 18.5" fill="none" stroke="#2a6db0" stroke-width="2.6" stroke-linecap="round"/></svg>
          Texto / URL</button>
        <button type="button" data-tipo="wifi">
          <svg viewBox="0 0 40 40"><path d="M6 15 a20 20 0 0 1 28 0 M11 21 a13 13 0 0 1 18 0 M16 27 a6.5 6.5 0 0 1 8 0" fill="none" stroke="#2a6db0" stroke-width="2.6" stroke-linecap="round"/><circle class="preenche" cx="20" cy="32" r="2.8" fill="#2a6db0"/></svg>
          Wi-Fi</button>
        <button type="button" data-tipo="pix">
          <svg viewBox="0 0 40 40"><path d="M20 5 L35 20 L20 35 L5 20 Z" fill="none" stroke="#2a6db0" stroke-width="2.6"/><path d="M20 13 L27 20 L20 27 L13 20 Z" fill="none" stroke="#c96f2e" stroke-width="2.2"/></svg>
          Pix</button>
        <button type="button" data-tipo="vcard">
          <svg viewBox="0 0 40 40"><circle cx="20" cy="14" r="6.5" fill="none" stroke="#2a6db0" stroke-width="2.6"/><path d="M7 35 c2-8 7-11 13-11 s11 3 13 11" fill="none" stroke="#2a6db0" stroke-width="2.6" stroke-linecap="round"/></svg>
          Contato</button>
      </div>

      <div data-campos="texto">
        <label for="f-texto">Texto ou URL</label>
        <textarea id="f-texto" rows="3">https://exemplo.br/azulejo</textarea>
      </div>
      <div data-campos="wifi" class="oculto">
        <label for="f-ssid">Nome da rede (SSID)</label>
        <input id="f-ssid" value="Casa;Azul:5G">
        <div class="duas">
          <div><label for="f-senha">Senha</label><input id="f-senha" value="azulejo;2026"></div>
          <div><label for="f-seguranca">Segurança</label>
            <select id="f-seguranca"><option>WPA</option><option>WEP</option><option value="nopass">sem senha</option></select></div>
        </div>
        <label><input type="checkbox" id="f-oculta" style="width:auto"> rede oculta</label>
      </div>
      <div data-campos="pix" class="oculto">
        <label for="f-chave">Chave Pix</label>
        <input id="f-chave" value="123e4567-e89b-12d3-a456-426655440000">
        <div class="duas">
          <div><label for="f-pix-nome">Nome do recebedor</label><input id="f-pix-nome" value="Fulano de Tal"></div>
          <div><label for="f-pix-cidade">Cidade</label><input id="f-pix-cidade" value="Brasília"></div>
        </div>
        <div class="duas">
          <div><label for="f-valor">Valor (R$, vazio = livre)</label><input id="f-valor" type="number" min="0" step="0.01" value="42.50"></div>
          <div><label for="f-txid">Identificador (txid)</label><input id="f-txid" value="AZULEJO475"></div>
        </div>
      </div>
      <div data-campos="vcard" class="oculto">
        <label for="f-nome">Nome completo</label>
        <input id="f-nome" value="Maria do Carmo Silva">
        <div class="duas">
          <div><label for="f-telefone">Telefone</label><input id="f-telefone" value="+55 11 98765-4321"></div>
          <div><label for="f-email">E-mail</label><input id="f-email" value="maria@exemplo.br"></div>
        </div>
        <div class="duas">
          <div><label for="f-empresa">Empresa</label><input id="f-empresa" value="Cerâmica Azul, Lda."></div>
          <div><label for="f-cargo">Cargo</label><input id="f-cargo" value="Mestra azulejista"></div>
        </div>
        <label for="f-cidade">Cidade</label>
        <input id="f-cidade" value="São Paulo">
      </div>

      <label>Correção de erros</label>
      <div class="niveis" id="niveis">
        <button type="button" data-nivel="L">L · 7%</button>
        <button type="button" data-nivel="M" class="ativo">M · 15%</button>
        <button type="button" data-nivel="Q">Q · 25%</button>
        <button type="button" data-nivel="H">H · 30%</button>
      </div>
      <button type="button" class="assentar" id="assentar">Assentar azulejo</button>
      <div id="erro" role="alert"></div>
    </section>
  </main>

  <section class="azulejo payload" aria-label="Payload gerado">
    <h2>O que está escrito no azulejo</h2>
    <code id="payload">—</code>
  </section>

  <section class="azulejo exemplos" aria-label="Exemplos da demo">
    <h2>Azulejos da demo</h2>
    <div class="grade">
      <button type="button" data-exemplo="texto">URL da oficina<small>https://exemplo.br/azulejo</small></button>
      <button type="button" data-exemplo="wifi">Wi-Fi da casa<small>senha com ; e : escapados</small></button>
      <button type="button" data-exemplo="pix">Pix de R$ 42,50<small>EMV com CRC16 no fim</small></button>
      <button type="button" data-exemplo="vcard">Contato da ceramista<small>vCard 3.0 completo</small></button>
    </div>
  </section>

  <footer>
    <div class="filete" aria-hidden="true">
      <svg viewBox="0 0 40 40"><path d="M4 26 q6-10 12 0 t12 0 t12 0" fill="none" stroke="#2a6db0" stroke-width="2.5"/><path d="M4 15 q6-10 12 0 t12 0 t12 0" fill="none" stroke="#7fb2dd" stroke-width="2.5"/></svg>
    </div>
    ARA 475 Azulejo · encoder próprio em Go (modo byte, Reed–Solomon, máscara por penalidade) · família ARA 4xx
  </footer>
</div>

<script>
"use strict";
var tipo = "texto", nivel = "M";
function $(id) { return document.getElementById(id); }
function valor(id) { return $(id).value; }

document.querySelectorAll(".tipos button").forEach(function (b) {
  b.addEventListener("click", function () { escolherTipo(b.dataset.tipo); });
});
document.querySelectorAll("#niveis button").forEach(function (b) {
  b.addEventListener("click", function () {
    nivel = b.dataset.nivel;
    document.querySelectorAll("#niveis button").forEach(function (o) {
      o.classList.toggle("ativo", o === b);
    });
    gerar();
  });
});
document.querySelectorAll("[data-exemplo]").forEach(function (b) {
  b.addEventListener("click", function () { escolherTipo(b.dataset.exemplo); });
});
function escolherTipo(t) {
  tipo = t;
  document.querySelectorAll(".tipos button").forEach(function (o) {
    o.classList.toggle("ativo", o.dataset.tipo === t);
  });
  document.querySelectorAll("[data-campos]").forEach(function (d) {
    d.classList.toggle("oculto", d.dataset.campos !== t);
  });
  gerar();
}
$("assentar").addEventListener("click", gerar);
document.querySelectorAll("input, textarea, select").forEach(function (campo) {
  campo.addEventListener("input", gerar);
  campo.addEventListener("change", gerar);
});

function pedido() {
  var p = { tipo: tipo, nivel: nivel };
  if (tipo === "texto") { p.texto = valor("f-texto"); }
  if (tipo === "wifi") {
    p.ssid = valor("f-ssid"); p.senha = valor("f-senha");
    p.seguranca = valor("f-seguranca"); p.oculta = $("f-oculta").checked;
  }
  if (tipo === "pix") {
    p.chave = valor("f-chave"); p.nome = valor("f-pix-nome");
    p.cidade = valor("f-pix-cidade"); p.txid = valor("f-txid");
    var v = parseFloat(valor("f-valor")); p.valor = isNaN(v) ? 0 : v;
  }
  if (tipo === "vcard") {
    p.nome = valor("f-nome"); p.telefone = valor("f-telefone");
    p.email = valor("f-email"); p.empresa = valor("f-empresa");
    p.cargo = valor("f-cargo"); p.cidade = valor("f-cidade");
  }
  return p;
}

var ultima = 0;
function gerar() {
  var minha = ++ultima;
  fetch("/api/gerar", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(pedido())
  }).then(function (r) {
    return r.json().then(function (j) { return { ok: r.ok, j: j }; });
  }).then(function (res) {
    if (minha !== ultima) { return; }
    if (!res.ok) {
      $("erro").textContent = res.j.erro || "não deu para assentar este azulejo";
      $("erro").style.display = "block";
      return;
    }
    $("erro").style.display = "none";
    var d = res.j;
    $("qr").innerHTML = d.svg;
    $("legenda").innerHTML = "versão <b>" + d.versao + "-" + d.nivel + "</b> · " +
      d.tamanho + "×" + d.tamanho + " módulos · máscara <b>" + d.mascara + "</b> · " +
      d.bytesPayload + " de " + d.capacidadeBytes + " bytes";
    $("payload").textContent = d.payload;
    var q = "?texto=" + encodeURIComponent(d.payload) + "&nivel=" + d.nivel;
    $("baixar-svg").href = "/api/qr.svg" + q;
    $("baixar-png").href = "/api/qr.png" + q;
    $("mascaras").innerHTML = d.penalidades.map(function (pen, i) {
      return "<span" + (i === d.mascara ? " class=\"escolhida\"" : "") +
        ">máscara<b>" + i + "</b>" + pen + "</span>";
    }).join("");
  }).catch(function () {
    if (minha !== ultima) { return; }
    $("erro").textContent = "o servidor local não respondeu — ele ainda está de pé?";
    $("erro").style.display = "block";
  });
}
gerar();
</script>
</body>
</html>
`
