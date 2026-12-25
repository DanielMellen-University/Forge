#!/usr/bin/env python3
"""Render docs/demo.png from the captured terminal session in
docs/demo-transcript.txt.

The transcript is real output from a clean checkout: build Forge, check
and build examples/hello, run the result, build again to show the
incremental skip, then print the dependency graph. This script only
draws that text in a terminal-style image. It does not invent output.

Needs Pillow: pip install pillow
Run from the repository root: python3 docs/make-demo.py
"""
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

ROOT = Path(__file__).resolve().parent.parent
TRANSCRIPT = ROOT / "docs" / "demo-transcript.txt"
OUT = ROOT / "docs" / "demo.png"

FONT_CANDIDATES = [
    "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf",
    "/usr/share/fonts/truetype/liberation/LiberationMono-Regular.ttf",
]


def load_font(size):
    for path in FONT_CANDIDATES:
        if Path(path).exists():
            return ImageFont.truetype(path, size)
    return ImageFont.load_default()


def main():
    lines = TRANSCRIPT.read_text(encoding="utf-8").rstrip("\n").split("\n")
    font = load_font(17)
    pad = 28
    line_height = 24
    probe = ImageDraw.Draw(Image.new("RGB", (10, 10)))
    text_width = max(probe.textlength(line, font=font) for line in lines)
    width = int(text_width) + pad * 2
    height = line_height * len(lines) + pad * 2 + 18
    image = Image.new("RGB", (width, height), (13, 17, 23))
    draw = ImageDraw.Draw(image)
    draw.rectangle([0, 0, width - 1, 34], fill=(22, 27, 34))
    for i, color in enumerate([(248, 81, 73), (210, 153, 34), (63, 185, 80)]):
        x = pad + i * 22
        draw.ellipse([x, 12, x + 11, 23], fill=color)
    draw.text((pad + 76, 9), "forge - examples/hello", font=font, fill=(139, 148, 158))
    y = pad + 18
    for line in lines:
        if line.startswith("$ "):
            color = (121, 192, 255)
        elif line.startswith("summary:") or line.startswith("hello from"):
            color = (63, 185, 80)
        else:
            color = (201, 209, 217)
        draw.text((pad, y), line, font=font, fill=color)
        y += line_height
    image.save(OUT)
    print(f"wrote {OUT} ({width}x{height})")


if __name__ == "__main__":
    main()
