#!/usr/bin/env python3
"""Gera logo.svg, print.png e demo.gif do ARA 676 (papel carbono).

Cena desenhada com PIL a partir dos valores reais da demo:
15 recebidos, 10 aplicados, 1 duplicado, buraco no seq 13,
2 conflitos, atraso médio 195 ms, estado final com 4 registros.
"""
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

ROOT = Path(__file__).resolve().parent.parent
ASSETS = ROOT / "assets"

BRANCA = (253, 252, 247)
ROSA = (243, 198, 207)
AMARELA = (244, 227, 161)
AZUL = (185, 210, 232)
CARBONO = (43, 43, 48)
TINTA = (51, 48, 42)
CANETA = (36, 54, 94)
CINZA = (107, 101, 87)
VERMELHO = (176, 42, 38)
MESA = (87, 70, 47)
MESA_CLARA = (109, 91, 67)


def fonte(tamanho, negrito=False):
    nomes = [
        "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if negrito
        else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
        "/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf" if negrito
        else "/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf",
    ]
    for nome in nomes:
        try:
            return ImageFont.truetype(nome, tamanho)
        except OSError:
            continue
    return ImageFont.load_default()


def folha(d, x, y, larg, alt, cor, titulo, via, linhas, alfa=255):
    d.rectangle([x, y, x + larg, y + alt], fill=cor, outline=(160, 150, 130), width=2)
    # furos de arquivamento + margem vermelha
    for fy in (y + 60, y + alt // 2, y + alt - 60):
        d.ellipse([x + 10, fy - 9, x + 28, fy + 9], fill=MESA, outline=(160, 150, 130))
    d.line([x + 44, y, x + 44, y + alt], fill=(200, 120, 120), width=2)
    d.text((x + 58, y + 18), titulo, font=fonte(19, True), fill=TINTA)
    d.text((x + larg - 150, y + 22), via, font=fonte(13), fill=CINZA)
    d.line([x + 58, y + 50, x + larg - 24, y + 50], fill=TINTA, width=3)
    # linhas pautadas
    for i in range(7):
        ly = y + 96 + i * 52
        d.line([x + 58, ly + 30, x + larg - 24, ly + 30], fill=(170, 185, 205), width=1)
    tinta = tuple(int(CANETA[i] * alfa / 255 + cor[i] * (1 - alfa / 255)) for i in range(3))
    for i, (rotulo, valor) in enumerate(linhas):
        ly = y + 78 + i * 52
        d.text((x + 58, ly - 14), rotulo.upper(), font=fonte(11), fill=CINZA)
        if valor:
            d.text((x + 58, ly + 2), valor, font=fonte(21), fill=tinta)


def cena(linhas, carimbo=None, progresso=1.0):
    img = Image.new("RGB", (1200, 800), MESA)
    d = ImageDraw.Draw(img)
    for x in range(0, 1200, 170):  # tábuas da mesa
        d.line([x, 0, x - 30, 800], fill=MESA_CLARA, width=3)
    d.text((48, 30), "ARA 676 — Réplica de Dados", font=fonte(34, True), fill=(247, 239, 220))
    d.text((48, 74), "O papel carbono entre sistemas: cada mudança sai em todas as cópias, na ordem.",
           font=fonte(17), fill=(234, 223, 198))
    larg, alt = 620, 520
    # vias de trás para a frente, carbono escuro entre elas
    folha(d, 150, 208, larg, alt, AZUL, "4ª VIA", "arquivo/replay", linhas, alfa=110)
    d.rectangle([134, 192, 134 + larg, 192 + alt], fill=CARBONO)
    folha(d, 118, 176, larg, alt, AMARELA, "3ª VIA", "conferência", linhas, alfa=145)
    d.rectangle([102, 160, 102 + larg, 160 + alt], fill=CARBONO)
    folha(d, 86, 144, larg, alt, ROSA, "2ª VIA", "réplica (destino)", linhas, alfa=190)
    d.rectangle([70, 128, 70 + larg, 128 + alt], fill=CARBONO)
    folha(d, 54, 112, larg, alt, BRANCA, "ORIGINAL", "origem", linhas, alfa=255)
    if carimbo:
        texto, cor = carimbo
        selo = Image.new("RGBA", (330, 92), (0, 0, 0, 0))
        sd = ImageDraw.Draw(selo)
        sd.rounded_rectangle([6, 6, 324, 86], radius=10, outline=cor + (225,), width=6)
        sd.text((165, 46), texto, font=fonte(38, True), fill=cor + (225,), anchor="mm")
        selo = selo.rotate(9, expand=True, resample=Image.BICUBIC)
        img.paste(selo, (392, 500), selo)
    # plaqueta de conferência com os valores reais da demo
    d.rounded_rectangle([820, 140, 1160, 640], radius=8, fill=BRANCA, outline=(160, 150, 130), width=2)
    d.text((844, 162), "CONFERÊNCIA (demo)", font=fonte(17, True), fill=TINTA)
    d.line([844, 194, 1136, 194], fill=TINTA, width=3)
    itens = [
        "15 recebidos · 14 únicos",
        "10 aplicados",
        "1 duplicado ignorado",
        "9 fora de ordem",
        "buraco no seq 13",
        "segurados: 14, 15",
        "2 conflitos",
        "  seq 9 versão divergente",
        "  seq 11 delete×update",
        "atraso médio 195 ms",
        "p95 420 ms · máx 420 ms",
        "estado final: 4 registros",
        "clientes 2 · pedidos 1",
        "estoque 1",
        "token_api ••••9f31",
    ]
    mostrados = max(1, int(len(itens) * progresso))
    for i, item in enumerate(itens[:mostrados]):
        d.text((844, 212 + i * 28), item, font=fonte(16), fill=TINTA)
    d.text((48, 756), "CDC simulado local — análise/replay do log fornecido, sem conectar em sistema real",
           font=fonte(15), fill=(247, 239, 220))
    return img


LINHAS_FINAL = [
    ("seq", "12"),
    ("tabela / chave", "pedidos / P-100"),
    ("operação", "update → enviado"),
    ("anotação", "aplicada na réplica"),
]


def main():
    ASSETS.mkdir(exist_ok=True)
    logo = """<svg xmlns="http://www.w3.org/2000/svg" width="240" height="240" viewBox="0 0 240 240" role="img" aria-label="ARA 676 — folhas de papel carbono">
<rect x="62" y="62" width="150" height="150" rx="6" fill="#b9d2e8"/>
<rect x="50" y="50" width="150" height="150" rx="6" fill="#f4e3a1"/>
<rect x="38" y="38" width="150" height="150" rx="6" fill="#f3c6cf"/>
<rect x="30" y="30" width="150" height="150" rx="6" fill="#2b2b30"/>
<rect x="22" y="22" width="150" height="150" rx="6" fill="#fdfcf7" stroke="#c9c2b2" stroke-width="2"/>
<line x1="48" y1="22" x2="48" y2="172" stroke="#c87878" stroke-width="2"/>
<circle cx="36" cy="52" r="6" fill="#57462f"/><circle cx="36" cy="97" r="6" fill="#57462f"/><circle cx="36" cy="142" r="6" fill="#57462f"/>
<text x="60" y="62" font-family="Georgia,serif" font-size="21" font-weight="bold" fill="#33302a">676</text>
<line x1="60" y1="84" x2="156" y2="84" stroke="#5b84ae" stroke-width="3"/>
<line x1="60" y1="106" x2="140" y2="106" stroke="#5b84ae" stroke-width="3"/>
<line x1="60" y1="128" x2="150" y2="128" stroke="#5b84ae" stroke-width="3"/>
<g transform="rotate(-9 118 150)"><rect x="58" y="134" width="120" height="32" rx="5" fill="none" stroke="#b02a26" stroke-width="3"/><text x="118" y="156" text-anchor="middle" font-family="monospace" font-size="15" font-weight="bold" fill="#b02a26">REPLICADO</text></g>
</svg>
"""
    (ASSETS / "logo.svg").write_text(logo, encoding="utf-8")

    cena(LINHAS_FINAL, carimbo=("REPLICADO", VERMELHO)).save(ASSETS / "print.png")

    quadros = []
    eventos = [
        ([("seq", "1"), ("tabela / chave", "clientes / C-001"),
          ("operação", "insert"), ("anotação", "")], None, 0.25),
        ([("seq", "1"), ("tabela / chave", "clientes / C-001"),
          ("operação", "insert"), ("anotação", "aplicada na réplica")],
         ("REPLICADO", VERMELHO), 0.45),
        ([("seq", "9"), ("tabela / chave", "clientes / C-002"),
          ("operação", "update (filial)"), ("anotação", "versão divergente")],
         ("CONFLITO", (140, 90, 0)), 0.7),
        ([("seq", "14"), ("tabela / chave", "pedidos / P-101"),
          ("operação", "insert"), ("anotação", "falta o seq 13…")],
         ("SEGURADO", CINZA), 0.85),
        (LINHAS_FINAL, ("REPLICADO", VERMELHO), 1.0),
        (LINHAS_FINAL, ("REPLICADO", VERMELHO), 1.0),
    ]
    for linhas, carimbo, progresso in eventos:
        quadros.append(cena(linhas, carimbo=carimbo, progresso=progresso))
    quadros[0].save(ASSETS / "demo.gif", save_all=True, append_images=quadros[1:],
                    duration=900, loop=0)
    print("assets gerados: logo.svg, print.png, demo.gif")


if __name__ == "__main__":
    main()
