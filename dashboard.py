"""A read-only Hamburg weather board for a hallway e-reader."""
import json
import math
import subprocess
import sys
import threading
import time
from datetime import date, datetime, timedelta
from html import escape
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from string import Template
from urllib.parse import urlsplit
from zoneinfo import ZoneInfo

from poster import frame

ROOT = Path(__file__).resolve().parent
BERLIN = ZoneInfo("Europe/Berlin")
STATE = Path.home() / "Library/Application Support/HamburgHallway"
CACHE = STATE / "forecast.json"
PAGE = Template((ROOT / "page.html").read_text())
KINDLE_PAGE = Template((ROOT / "kindle.html").read_text())
ART = (ROOT / "hotel.jpg").read_bytes()
SOURCE = (
    "https://api.open-meteo.com/v1/forecast?latitude=53.55&longitude=9.99"
    "&current=temperature_2m,apparent_temperature,weather_code"
    "&daily=temperature_2m_min,temperature_2m_max,weather_code,precipitation_probability_max,sunrise,sunset"
    "&forecast_days=4&timezone=Europe%2FBerlin"
)
DAYS = "Montag Dienstag Mittwoch Donnerstag Freitag Samstag Sonntag".split()
MONTHS = "Januar Februar März April Mai Juni Juli August September Oktober November Dezember".split()
QUOTES = (
    "Lass die Hand einen Atemzug lang auf der Türklinke ruhen.",
    "Spür den Boden unter deinen Füßen, bevor du den ersten Schritt machst.",
    "Schau kurz zum Himmel. Welche Farbe hat er gerade?",
    "Atme langsam aus. Lass dabei die Schultern sinken.",
    "Hör einen Moment hin. Welches Geräusch kommt aus der Ferne?",
    "Nimm einen ruhigen Atemzug mit hinaus.",
    "Gönn dir zwischen Schlüssel und Tür einen stillen Augenblick.",
)
CODES = {0:"Klar", 1:"Meist klar", 2:"Wolkig", 3:"Bedeckt", 45:"Nebel", 48:"Reifnebel",
         51:"Nieselregen", 53:"Nieselregen", 55:"Nieselregen", 56:"Eisnieseln", 57:"Eisnieseln",
         61:"Leichter Regen", 63:"Regen", 65:"Starkregen", 66:"Eisregen", 67:"Eisregen",
         71:"Leichter Schnee", 73:"Schneefall", 75:"Starker Schnee", 77:"Schneegriesel",
         80:"Regenschauer", 81:"Regenschauer", 82:"Starke Schauer", 85:"Schneeschauer",
         86:"Schneeschauer", 95:"Gewitter", 96:"Hagelgewitter", 99:"Hagelgewitter"}


def load_cache() -> dict:
    try:
        cached = json.loads(CACHE.read_text())
        if isinstance(cached.get("current"), dict) and isinstance(cached.get("daily"), dict):
            return cached
    except (OSError, ValueError, AttributeError):
        pass
    return {}


weather = load_cache()
lock = threading.Lock()
next_fetch = 0.0


def forecast() -> dict:
    global weather, next_fetch
    with lock:
        if time.monotonic() >= next_fetch:
            next_fetch = time.monotonic() + 60
            try:
                response = subprocess.run(
                    ["/usr/bin/curl", "-fsS", "--max-time", "8", SOURCE],
                    check=True, stdout=subprocess.PIPE, stderr=subprocess.PIPE,
                )
                fresh = json.loads(response.stdout)
                datetime.fromisoformat(fresh["current"]["time"])
                dates = fresh["daily"]["time"]
                if not dates or not all(isinstance(value, list) and len(value) == len(dates)
                                        for value in fresh["daily"].values()):
                    raise ValueError("Incomplete forecast")
                temp = CACHE.with_suffix(".tmp")
                temp.write_text(json.dumps(fresh))
                temp.replace(CACHE)
                weather = fresh
                next_fetch = time.monotonic() + 900
            except (OSError, ValueError, KeyError, TypeError, subprocess.SubprocessError) as error:
                print(f"Weather update failed: {type(error).__name__}", file=sys.stderr, flush=True)
        return weather


def amount(value: object, unit: str) -> str:
    if isinstance(value, (int, float)) and math.isfinite(value):
        return f"{round(value)}{unit}".replace("-", "−")
    return "–"


def display_fields(now: datetime, data: dict) -> dict:
    today = now.date()
    current = data.get("current", {})
    daily = data.get("daily", {})
    rows = {day: {key: values[i] for key, values in daily.items() if i < len(values)}
            for i, day in enumerate(daily.get("time", []))}
    stamp = current.get("time")
    age = (now - datetime.fromisoformat(stamp).replace(tzinfo=BERLIN)).total_seconds() if stamp else None
    usable = age is not None and -900 <= age <= 7200
    if not usable:
        current = {}
    report = "Wetterdaten fehlen"
    if stamp:
        updated = datetime.fromisoformat(stamp)
        report = ("Wetterstand " if usable else "Letzter Wetterstand ") + updated.strftime("%d.%m. %H:%M")
    outlook = []
    cards = []
    for offset in range(1, 4):
        day = today + timedelta(days=offset)
        row = rows.get(day.isoformat(), {})
        item = dict(day=f"{DAYS[day.weekday()][:2]} · {day:%d.%m.}",
                    range=amount(row.get("temperature_2m_max"), "°") + " / " + amount(row.get("temperature_2m_min"), "°"),
                    condition=CODES.get(row.get("weather_code"), "–"),
                    rain=amount(row.get("precipitation_probability_max"), " %"))
        outlook.append(item)
        cards.append('<td><b>{day}</b><strong>{range}</strong><span>{condition}</span><small>Regen {rain}</small></td>'.format(**item))
    row = rows.get(today.isoformat(), {})
    sunrise = (row.get("sunrise") or "–")[-5:]
    sunset = (row.get("sunset") or "–")[-5:]
    return dict(
        clock=now.strftime("%H:%M"), refresh=60-now.second,
        date=f"{DAYS[now.weekday()]}, {today.day}. {MONTHS[today.month-1]} {today.year}",
        temp=amount(current.get("temperature_2m"), "°"),
        feels=amount(current.get("apparent_temperature"), "°"),
        condition=CODES.get(current.get("weather_code"), "Wetter fehlt"),
        outlook=outlook, cards="".join(cards), sunrise=escape(sunrise), sunset=escape(sunset),
        quote=QUOTES[today.toordinal() % len(QUOTES)], report=report,
    )


class Board(BaseHTTPRequestHandler):
    def do_GET(self) -> None:
        path = urlsplit(self.path).path
        if path == "/" and (ROOT / "dist/hafenhotel.html").is_file():
            body = (ROOT / "dist/hafenhotel.html").read_bytes()
            mime, cache = "text/html; charset=utf-8", "no-store"
        elif path in ("/", "/kindle", "/frame.png", "/board.json", "/web"):
            data = forecast()
            fields = display_fields(datetime.now(BERLIN), data)
            cache = "no-store"
            if path == "/frame.png":
                body, mime = frame(fields), "image/png"
            elif path == "/board.json":
                body = json.dumps(fields, ensure_ascii=False).encode()
                mime = "application/json; charset=utf-8"
            elif path in ("/", "/kindle"):
                body = KINDLE_PAGE.substitute(refresh=fields["refresh"], stamp=int(time.time())).encode()
                mime = "text/html; charset=utf-8"
            else:
                body = PAGE.substitute(fields).encode()
                mime = "text/html; charset=utf-8"
        elif path == "/hotel.jpg":
            body, mime, cache = ART, "image/jpeg", "public, max-age=86400"
        else:
            self.send_error(404)
            return
        self.send_response(200)
        self.send_header("Content-Type", mime)
        self.send_header("Content-Length", str(len(body)))
        self.send_header("Cache-Control", cache)
        self.end_headers()
        self.wfile.write(body)

    def log_message(self, *args: object) -> None:
        pass


if __name__ == "__main__":
    STATE.mkdir(parents=True, exist_ok=True)
    address = subprocess.check_output(["/usr/sbin/ipconfig", "getifaddr", "en0"], text=True).strip()
    ThreadingHTTPServer((address, 8784), Board).serve_forever()
