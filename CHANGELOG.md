# Changelog

## 1.0.0 — 2026-12-14

- Lançamento do ARA 475 · Azulejo, gerador de QR Code 100% local em Go
  (só stdlib), na parede de azulejos portugueses em `127.0.0.1:4750`.
- Encoder QR próprio: modo byte, versões 1–40, Reed–Solomon sobre
  GF(256), entrelaçamento de blocos, as 8 máscaras avaliadas pelas
  quatro regras de penalidade e informações de formato/versão (BCH).
- Payloads: texto/URL, Wi-Fi (com escape de `\;,: "`, rede oculta e
  `nopass`), Pix copia-e-cola (EMV + CRC16-CCITT) e contato vCard 3.0
  (escape e dobra de linhas em 75 octetos).
- Saídas em SVG, PNG (`image/png` da stdlib), blocos no terminal e JSON.
- CLI `demo`/`gerar`/`serve`/`grafico`/`help`, API JSON com
  200/400/404/405 e gráfico de capacidades gerado pelo próprio código.
