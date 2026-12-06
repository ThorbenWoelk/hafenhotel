"""Build the single HTML file that runs on the Kindle."""
import base64
import json
from io import BytesIO
from pathlib import Path

from dashboard import CODES, DAYS, MONTHS, QUOTES, SOURCE
from poster import illustration

ROOT = Path(__file__).resolve().parent


def build() -> Path:
    art = BytesIO()
    illustration().quantize(colors=16).save(art, format="PNG", bits=4)
    page = (ROOT / "standalone/template.html").read_text()
    page = page.replace("__ART__", base64.b64encode(art.getvalue()).decode())
    for key, value in dict(source=SOURCE, codes=CODES, days=DAYS, months=MONTHS, quotes=QUOTES).items():
        page = page.replace("__" + key.upper() + "__", json.dumps(value, ensure_ascii=False))
    out = ROOT / "dist/hafenhotel.html"
    out.parent.mkdir(exist_ok=True)
    tmp = out.with_suffix(".tmp")
    tmp.write_text(page, encoding="utf-8")
    tmp.replace(out)
    return out


if __name__ == "__main__":
    print(build())
