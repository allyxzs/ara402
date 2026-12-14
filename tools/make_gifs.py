#!/usr/bin/env python3
"""Gera assets/demo.gif e assets/print.png (820x460) a partir da saída real
de `bin/ara402 demo`, desenhada como manifesto afixado no porão: tábuas de
madeira, folha pautada e carimbo de conferência. Requer Pillow."""
import subprocess
import sys
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

ROOT = Path(__file__).resolve().parent.parent
W, H = 820, 460
WOOD = (46, 36, 26)
WOOD_LINE = (32, 24, 16)
PAPER = (243, 234, 214)
PAPER_LINE = (216, 200, 164)
INK = (43, 33, 24)
FADED = (122, 92, 56)
STAMP = (138, 59, 42)
IRON = (109, 116, 120)

FONT_CANDIDATES = [
    "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf",
    "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
]
SERIF_CANDIDATES = [
    "/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf",
    "/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf",
]


def font(candidates, size):
    for path in candidates:
        if Path(path).exists():
            return ImageFont.truetype(path, size)
    return ImageFont.load_default()


def demo_lines():
    out = subprocess.run(
        [str(ROOT / "bin" / "ara402"), "demo"],
        capture_output=True, text=True, check=True, cwd=ROOT,
    ).stdout
    lines = [ln.rstrip() for ln in out.splitlines() if ln.strip()]
    # A folha comporta o essencial: cabeçalho, resumo e os primeiros achados.
    keep = []
    for ln in lines:
        keep.append(ln)
        if ln.startswith("[sem uso aparente"):
            break
    return keep[:14]


def draw_frame(lines, shown):
    img = Image.new("RGB", (W, H), WOOD)
    d = ImageDraw.Draw(img)
    for y in range(0, H, 46):  # tábuas do porão
        d.line([(0, y), (W, y)], fill=WOOD_LINE, width=3)
    # folha do manifesto
    d.rectangle([36, 26, W - 36, H - 26], fill=PAPER, outline=(31, 26, 21), width=3)
    d.rectangle([44, 34, W - 44, H - 34], outline=(138, 107, 66), width=1)
    for x, y in [(52, 42), (W - 52, 42), (52, H - 42), (W - 52, H - 42)]:  # rebites
        d.ellipse([x - 6, y - 6, x + 6, y + 6], fill=IRON, outline=(25, 29, 31))
    title = font(SERIF_CANDIDATES, 30)
    mono = font(FONT_CANDIDATES, 14)
    small = font(FONT_CANDIDATES, 12)
    d.text((W // 2, 62), "L A S T R O", font=title, fill=INK, anchor="mm")
    d.text((W // 2, 88), "manifesto de carga · porão nº 402 · auditoria offline",
           font=small, fill=FADED, anchor="mm")
    d.line([(70, 104), (W - 70, 104)], fill=FADED, width=2)
    y = 118
    for ln in lines[:shown]:
        color = STAMP if ln.startswith("[") else INK
        d.text((70, y), ln if len(ln) <= 80 else ln[:79] + "…", font=mono, fill=color)
        d.line([(70, y + 17), (W - 70, y + 17)], fill=PAPER_LINE, width=1)
        y += 19
    if shown >= len(lines):  # carimbo final
        stamp = Image.new("RGBA", (300, 44), (0, 0, 0, 0))
        sd = ImageDraw.Draw(stamp)
        sd.rectangle([2, 2, 298, 42], outline=STAMP + (220,), width=3)
        sd.text((150, 22), "CONFERIDO NO PORÃO", font=font(FONT_CANDIDATES, 17),
                fill=STAMP + (220,), anchor="mm")
        img.paste(stamp.rotate(4, expand=True), (W - 360, H - 88),
                  stamp.rotate(4, expand=True))
    return img


def main():
    lines = demo_lines()
    frames = [draw_frame(lines, n) for n in range(1, len(lines) + 1)]
    frames += [frames[-1]] * 6  # pausa no carimbo
    assets = ROOT / "assets"
    assets.mkdir(exist_ok=True)
    frames[0].save(assets / "demo.gif", save_all=True, append_images=frames[1:],
                   duration=420, loop=0)
    frames[-1].save(assets / "print.png")
    print(f"demo.gif/print.png gerados: {len(frames)} quadros, {W}x{H}, "
          f"{len(lines)} linhas reais da demo")
    return 0


if __name__ == "__main__":
    sys.exit(main())
