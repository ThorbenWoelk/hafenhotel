"""Render one complete portrait frame for the Paperwhite's legacy browser."""
from functools import lru_cache
from io import BytesIO
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont, ImageOps

FONT_DIR = Path("/System/Library/Fonts/Supplemental")
WIDTH, HEIGHT = 1072, 1200
INK, PAPER = 17, 255
SERIF = "Georgia"
BOLD = "Arial Bold"
ITALIC = "Georgia Italic"


@lru_cache(maxsize=128)
def font(name, size):
    return ImageFont.truetype(str(FONT_DIR / (name + ".ttf")), size)


@lru_cache(maxsize=1)
def illustration():
    with Image.open(Path(__file__).with_name("hotel.jpg")) as source:
        art = ImageOps.fit(source.convert("L"), (WIDTH - 16, 228), centering=(0.5, 0.49))
        return ImageOps.autocontrast(art, cutoff=1)


def frame(fields):
    sheet = Image.new("L", (WIDTH, HEIGHT), PAPER)
    draw = ImageDraw.Draw(sheet)

    def text(x, y, value, size, face=SERIF, width=WIDTH-42, fill=INK):
        selected = font(face, size)
        while draw.textlength(value, font=selected) > width and size > 14:
            size -= 1
            selected = font(face, size)
        draw.text((x, y), value, font=selected, fill=fill, anchor="mm")

    def rule(y):
        draw.line((22, y, WIDTH-22, y), fill=80, width=2)

    mid = WIDTH // 2
    draw.rectangle((3, 3, WIDTH-4, HEIGHT-4), outline=INK, width=3)
    text(mid, 46, "Hafenhotel  ·  Hamburg", 62)
    sheet.paste(illustration(), (8, 88))
    draw.rectangle((8, 316, WIDTH-9, 372), fill=48)
    text(mid, 343, fields["date"], 38, BOLD, fill=PAPER)

    draw.line((681, 393, 681, 608), fill=96, width=2)
    text(345, 411, "ORTSZEIT", 33, BOLD)
    text(345, 523, fields["clock"], 220, BOLD, 644)
    text(870, 411, fields["condition"], 41, BOLD, 353)
    text(870, 513, fields["temp"], 164, BOLD, 355)
    text(870, 596, "Gefühlt " + fields["feels"], 36)
    rule(628)
    for i, forecast in enumerate(fields["outlook"]):
        left = i * WIDTH // 3
        x = left + WIDTH // 6
        if i:
            draw.line((left, 650, left, 866), fill=132, width=2)
        text(x, 669, forecast["day"], 41, BOLD, 330)
        text(x, 743, forecast["range"], 72, BOLD, 322)
        text(x, 812, forecast["condition"], 39, SERIF, 328)
        text(x, 858, "Regen " + forecast["rain"], 32, BOLD, 323)
    rule(893)
    text(mid, 934, "Sonnenaufgang " + fields["sunrise"] + "   ·   Untergang " + fields["sunset"], 39, SERIF)
    rule(970)

    quote = "„" + fields["quote"] + "“"
    words = quote.split()
    split = min(range(1, len(words)), key=lambda n: abs(
        draw.textlength(" ".join(words[:n]), font=font(ITALIC, 49)) -
        draw.textlength(" ".join(words[n:]), font=font(ITALIC, 49))))
    for i, line in enumerate((" ".join(words[:split]), " ".join(words[split:]))):
        text(mid, 1018 + 54*i, line, 49, ITALIC, 1008)
    text(mid, 1131, fields["report"] + "   ·   Open-Meteo", 27, BOLD, fill=64)
    output = BytesIO()
    # Keep the PNG small and use the panel's 16 shades.
    sheet.point([round(v/17)*17 for v in range(256)]).convert("P", palette=Image.Palette.ADAPTIVE, colors=16).save(output, "PNG", bits=4)
    return output.getvalue()
