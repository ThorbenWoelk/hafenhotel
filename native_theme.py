"""Generate the native client's bundled and remotely refreshable dashboard artwork."""
import base64
import json
from io import BytesIO
from pathlib import Path

from dashboard import CODES, DAYS, MONTHS, QUOTES, SOURCE
from poster import illustration

ROOT = Path(__file__).resolve().parent


def build():
    image = BytesIO()
    illustration().save(image, "PNG")
    theme = dict(version=1, title="Hafenhotel · Hamburg",
                 art=base64.b64encode(image.getvalue()).decode(),
                 days=DAYS, months=MONTHS, quotes=QUOTES, codes=CODES)
    (ROOT / "native/assets/source.txt").write_text(SOURCE, encoding="utf-8")
    output = ROOT / "native/assets/theme.json"
    output.write_text(json.dumps(theme, ensure_ascii=False), encoding="utf-8")


if __name__ == "__main__":
    build()
