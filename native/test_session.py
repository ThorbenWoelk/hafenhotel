"""Run the production session loop against a virtual PW3 clock, radio, display and RTC."""
from pathlib import Path
import os
import subprocess
import tempfile
import unittest

SESSION = Path(__file__).resolve().parent / "package/session.sh"
DRIVER = r'''
set -eu
STATE="$SIM/state"; LOCK="$SIM/lock"; RTC="$SIM/alarm"; POWER="$SIM/power"
RENDER="$SIM/render"; EIPS="$SIM/display"; TOUCH_WAIT=5
. "$SESSION"
date() { if [ "$1" = +%s ]; then cat "$SIM/time"; else command date "$@"; fi; }
sleep() { echo $(( $(cat "$SIM/time") + $1 )) > "$SIM/time"; }
property() {
    case "$2" in
        flIntensity) echo 9;; preventScreenSaver) echo 0;;
        wirelessEnable) cat "$SIM/wifi";;
        cmState) if [ "$SCENARIO" = no_wifi ]; then echo IDLE; else echo CONNECTED; fi;;
    esac
}
setprop() {
    echo "$2 $3" >> "$SIM/events"
    if [ "$2" = wirelessEnable ]; then echo "$3" > "$SIM/wifi"; fi
}
stop() { echo framework-off >> "$SIM/events"; }
start() { echo framework-on >> "$SIM/events"; }
enter_suspend() {
    alarm=$(cat "$RTC")
    [ "$alarm" -gt "$(date +%s)" ] && [ "$(cat "$SIM/wifi")" = 0 ] || exit 72
    echo "suspend $alarm" >> "$SIM/events"
    if [ "$SCENARIO" = refuse ]; then return 1; fi
    if [ "$SCENARIO" = early ]; then sleep 2; else echo "$alarm" > "$SIM/time"; fi
    echo 0 > "$RTC"
    if [ "$(grep -c '^suspend' "$SIM/events")" = 31 ]; then touch "$STATE/STOP"; fi
}
session
'''


class DutyCycle(unittest.TestCase):
    def simulate(self, scenario, success):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            (root / "state").mkdir()
            for name, value in dict(time="1800000000", wifi="1", power="standby mem", alarm="0").items():
                (root / name).write_text(value)
            if scenario == "busy":
                (root / "alarm").write_text("1900000000")
            for name in ("render", "display"):
                path = root / name
                path.write_text('#!/bin/sh\necho "' + name + ' $*" >> "$SIM/events"\n')
                path.chmod(0o755)
            p = subprocess.run(["sh", "-c", DRIVER], timeout=15, capture_output=True,
                               env={**os.environ, "SIM":tmp, "SESSION":str(SESSION), "SCENARIO":scenario})
            self.assertEqual(p.returncode == 0, success, (p.returncode, p.stderr))
            events = (root / "events").read_text().splitlines()
            self.assertEqual(events[-4:], ["wirelessEnable 1", "flIntensity 9",
                                           "preventScreenSaver 0", "framework-on"])
            self.assertFalse((root / "lock").exists())
            return events, (root / "alarm").read_text().strip()

    def test_two_quarters_and_next_weather_refresh(self):
        events, _ = self.simulate("normal", True)
        sleeps = [int(e.split()[1]) for e in events if e.startswith("suspend ")]
        self.assertEqual(sleeps, [1800000000 + 60*i for i in range(1,32)])
        self.assertEqual(sum(e.startswith("render -budget") for e in events), 3)
        self.assertEqual(sum(e.startswith("render -offline") for e in events), 31)

    def test_wifi_unavailable_keeps_clock_schedule(self):
        events, _ = self.simulate("no_wifi", True)
        self.assertEqual(sum(e.startswith("suspend ") for e in events), 31)
        self.assertFalse(any(e.startswith("render -budget") for e in events))

    def test_busy_alarm_is_preserved(self):
        events, alarm = self.simulate("busy", False)
        self.assertEqual(alarm,"1900000000")
        self.assertFalse(any(e.startswith("suspend ") for e in events))

    def test_suspend_failure_restores_reader(self):
        self.simulate("refuse", False)

    def test_manual_wake_and_tap_exits(self):
        events,_ = self.simulate("early", True)
        self.assertIn("render exit-tap",events)


if __name__ == "__main__":
    unittest.main()
