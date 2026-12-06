#!/bin/sh
# KUAL extension for the Paperwhite 3. All persistent files live on user storage.
set -eu
BASE=$(cd "$(dirname "$0")" && pwd)
RENDER="$BASE/hafenhotel"
STATE="$BASE/state"
LOCK=/tmp/hafenhotel-pw3.lock
RTC=/sys/class/rtc/rtc0/wakealarm
POWER=/sys/power/state
EIPS=/usr/sbin/eips
TOUCH_WAIT=5
mkdir -p "$STATE"

enter_suspend() { printf 'mem\n' > "$POWER"; }
. "$BASE/session.sh"

case "${1:-}" in
    start) nohup sh "$BASE/control.sh" run </dev/null >/dev/null 2>&1 & ;;
    run) session ;;
    stop) : > "$STATE/STOP" ;;
    *) echo "usage: control.sh start|stop" >&2; exit 2 ;;
esac
