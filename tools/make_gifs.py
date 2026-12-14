#!/usr/bin/env python3
"""Gera assets/demo.gif e assets/print.png (820x460) a partir da saída real
de `bin/ara402 demo`, desenhada na identidade da interface: folha de
alfândega pautada com furos de fichário e margem vermelha sobre o
mata-borrão verde, balança de ponteiro com o peso total, linhas de
romaneio pontilhadas e carimbos rotacionados (CONFERIDO, DIVERGÊNCIA,
SEM LASTRO) conforme os achados reais da demo. Requer Pillow."""
import math
import re
import subprocess
import sys
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

ROOT = Path(__file__).resolve().parent.parent
W, H = 820, 460
DESK = (34, 51, 42)
PAPER = (246, 239, 219)
RULE = (143, 168, 196)
INK = (42, 33, 24)
FADED = (92, 70, 48)
DOTS = (154, 133, 94)
BLUE_STAMP = (39, 75, 115)
RED_STAMP = (156, 50, 38)
OCHRE_STAMP = (138, 90, 20)

MONO = [
    "/usr/share/fonts/truetype/dejavu/DejaVuSansMono-Bold.ttf",
    "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf",
]
MONO_REG = ["/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf"]
SERIF = [
    "/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf",
    "/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf",
]
SERIF_IT = ["/usr/share/fonts/truetype/dejavu/DejaVuSerif-Italic.ttf"]


def font(candidates, size):
    for path in candidates:
        if Path(path).exists():
            return ImageFont.truetype(path, size)
    return ImageFont.load_default()


def demo_output():
    out = subprocess.run(
        [str(ROOT / "bin" / "ara402"), "demo"],
        capture_output=True, text=True, check=True, cwd=ROOT,
    ).stdout
    lines = [ln.rstrip() for ln in out.splitlines() if ln.strip()]

    def count(pattern):
        m = re.search(pattern, out)
        return int(m.group(1)) if m else 0

    facts = {
        "total": count(r"Dependências declaradas: (\d+)"),
        "divergences": count(r"\[versões divergentes[^\]]*\] (\d+)"),
        "unpinned": count(r"\[sem pin de versão\] (\d+)"),
    }
    keep = []
    for ln in lines:
        keep.append(ln)
        if ln.startswith("[sem uso aparente"):
            break
    return keep[:11], facts


def draw_dial(d, cx, cy, r, total, fraction):
    """Balança de ponteiro: mostrador semicircular, marcas e agulha."""
    d.pieslice([cx - r, cy - r, cx + r, cy + r], 180, 360,
               fill=(255, 252, 240), outline=FADED, width=3)
    d.line([(cx - r, cy), (cx + r, cy)], fill=FADED, width=2)
    for i in range(13):
        ang = math.pi - i * (math.pi / 12)
        r1 = r - (16 if i % 3 == 0 else 10)
        d.line([(cx + math.cos(ang) * r1, cy - math.sin(ang) * r1),
                (cx + math.cos(ang) * (r - 3), cy - math.sin(ang) * (r - 3))],
               fill=FADED, width=3 if i % 3 == 0 else 2)
    shown = total * fraction
    ang = math.pi - min(shown, 60) / 60 * math.pi
    d.line([(cx, cy), (cx + math.cos(ang) * (r - 14), cy - math.sin(ang) * (r - 14))],
           fill=RED_STAMP, width=4)
    d.ellipse([cx - 8, cy - 8, cx + 8, cy + 8], fill=(51, 71, 94), outline=(29, 44, 61), width=2)
    d.text((cx, cy + 16), f"{int(round(shown))} dependências",
           font=font(MONO, 13), fill=INK, anchor="mm")
    d.text((cx, cy + 34), "PESO TOTAL DA CARGA",
           font=font(MONO_REG, 10), fill=FADED, anchor="mm")


def draw_stamp(img, text, sub, color, angle, pos):
    stamp = Image.new("RGBA", (238, 56), (0, 0, 0, 0))
    sd = ImageDraw.Draw(stamp)
    sd.rectangle([3, 3, 235, 53], outline=color + (225,), width=4)
    sd.rectangle([9, 9, 229, 47], outline=color + (225,), width=2)
    sd.text((119, 22), text, font=font(MONO, 19), fill=color + (225,), anchor="mm")
    sd.text((119, 41), sub, font=font(MONO_REG, 11), fill=color + (225,), anchor="mm")
    rotated = stamp.rotate(angle, expand=True, resample=Image.BICUBIC)
    img.paste(rotated, pos, rotated)


def draw_frame(lines, shown, facts, stamps):
    img = Image.new("RGB", (W, H), DESK)
    d = ImageDraw.Draw(img)
    # folha do manifesto sobre a mesa
    d.rectangle([30, 20, W - 30, H - 20], fill=PAPER, outline=(203, 189, 151), width=2)
    for y in range(48, H - 20, 28):  # pauta
        d.line([(30, y), (W - 30, y)], fill=(214, 222, 232), width=1)
    for y in range(62, H - 30, 84):  # furos de fichário
        d.ellipse([44, y, 60, y + 16], fill=DESK, outline=(160, 140, 95), width=2)
    d.line([(86, 20), (86, H - 20)], fill=(196, 130, 118), width=2)  # margem vermelha
    d.line([(90, 20), (90, H - 20)], fill=(214, 170, 160), width=1)
    # anel de café
    d.ellipse([W - 190, H - 150, W - 82, H - 42], outline=(226, 205, 170), width=9)

    d.text((108, 42), "ALFÂNDEGA DO PORTO · FORMULÁRIO Nº 402-A",
           font=font(MONO_REG, 12), fill=FADED)
    d.text((108, 76), "L A S T R O", font=font(SERIF, 36), fill=INK, anchor="lm")
    d.text((108, 104), "O peso de cada dependência, conferido no porão",
           font=font(SERIF_IT, 15), fill=FADED, anchor="lm")
    d.line([(108, 120), (W - 54, 120)], fill=FADED, width=3)
    d.line([(108, 124), (W - 54, 124)], fill=FADED, width=1)
    draw_dial(d, W - 140, 80, 58, facts["total"], shown / max(len(lines), 1))

    mono = font(MONO_REG, 13)
    y = 140
    for ln in lines[:shown]:
        color = RED_STAMP if ln.startswith("[") else INK
        text = ln if len(ln) <= 82 else ln[:81] + "…"
        d.text((108, y), text, font=mono, fill=color)
        for x in range(108, W - 54, 9):  # pontilhado do romaneio
            d.point((x, y + 16), fill=DOTS)
            d.point((x + 1, y + 16), fill=DOTS)
        y += 20

    if stamps >= 1:
        draw_stamp(img, "CONFERIDO", "auditoria offline · sem rede",
                   BLUE_STAMP, 5, (96, H - 94))
    if stamps >= 2 and facts["divergences"]:
        draw_stamp(img, "DIVERGÊNCIA", f"{facts['divergences']} versões em conflito",
                   RED_STAMP, -3.5, (322, H - 100))
    if stamps >= 3 and facts["unpinned"]:
        draw_stamp(img, "SEM LASTRO", f"{facts['unpinned']} amarrações frouxas",
                   OCHRE_STAMP, 2.5, (540, H - 92))
    return img


def main():
    lines, facts = demo_output()
    frames = [draw_frame(lines, n, facts, 0) for n in range(1, len(lines) + 1)]
    for s in (1, 2, 3):  # os carimbos descem um a um
        frames.append(draw_frame(lines, len(lines), facts, s))
    frames += [frames[-1]] * 6  # pausa na folha carimbada
    assets = ROOT / "assets"
    assets.mkdir(exist_ok=True)
    frames[0].save(assets / "demo.gif", save_all=True, append_images=frames[1:],
                   duration=420, loop=0)
    frames[-1].save(assets / "print.png")
    print(f"demo.gif/print.png gerados: {len(frames)} quadros, {W}x{H}, "
          f"{len(lines)} linhas reais da demo, fatos={facts}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
