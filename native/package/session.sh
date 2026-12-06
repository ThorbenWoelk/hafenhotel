# Native PW3 session; control.sh supplies device paths and the suspend operation.
log() { printf '%s %s\n' "$(date -u '+%Y-%m-%dT%H:%M:%SZ')" "$*" >> "$STATE/session.log"; }
fail() { log "$*"; exit 1; }
property() { lipc-get-prop "$1" "$2"; }
setprop() { lipc-set-prop "$1" "$2" "$3"; }

# A pre-existing alarm belongs to the reader. Clear only a deadline we set ourselves.
clear_our_alarm() {
    if [ -n "$armed" ] && [ "$(cat "$RTC")" = "$armed" ]; then
        printf '0\n' > "$RTC"
    fi
    armed=
}
restore() {
    set +e
    clear_our_alarm
    if [ "$changed" = yes ]; then
        setprop com.lab126.cmd wirelessEnable "$saved_wifi"
        setprop com.lab126.powerd flIntensity "$saved_light"
        setprop com.lab126.powerd preventScreenSaver "$saved_saver"
    fi
    if [ "$framework" = yes ]; then start framework; fi
    rm -f "$LOCK/frame.png"
    rmdir "$LOCK"
}
# Keep every network operation inside the current minute; render the clock first.
refresh_weather() {
    until_tick=$1
    setprop com.lab126.cmd wirelessEnable 1
    limit=$(($(date +%s)+25))
    while [ "$(property com.lab126.wifid cmState)" != CONNECTED ]; do
        now=$(date +%s)
        if [ "$now" -ge "$limit" ] || [ $((until_tick-now)) -le 5 ]; then
            setprop com.lab126.cmd wirelessEnable 0
            log "no Wi-Fi before deadline; retaining cached weather"
            return
        fi
        sleep 1
    done
    budget=$((until_tick-$(date +%s)-4))
    if [ "$budget" -gt 0 ]; then
        [ "$budget" -le 22 ] || budget=22
        "$RENDER" -budget "${budget}s" -state "$STATE" -output "$LOCK/frame.png" 2>>"$STATE/session.log"
        "$EIPS" -f -g "$LOCK/frame.png"
    fi
    setprop com.lab126.cmd wirelessEnable 0
}
suspend_until() {
    # Verify the hardware alarm before committing to suspend. Never erase another alarm.
    pending=$(cat "$RTC")
    [ -z "$pending" ] || [ "$pending" = 0 ] || fail "RTC busy; returning to reader"
    armed=$1
    # Use the actual RTC epoch on hardware that exposes it (system time can be NTP-adjusted).
    if [ -r "${RTC%/*}/since_epoch" ]; then
        armed=$(( $(cat "${RTC%/*}/since_epoch") + $1 - $(date +%s) ))
    fi
    printf '%s\n' "$armed" > "$RTC" || fail "could not arm RTC"
    [ "$(cat "$RTC")" = "$armed" ] || fail "RTC deadline did not read back"
    if [ $(($1-$(date +%s))) -ge 5 ]; then
        enter_suspend || fail "suspend failed"
    fi
    clear_our_alarm
}
session() {
    mkdir "$LOCK" 2>/dev/null || exit 0
    armed= changed=no framework=no
    trap restore EXIT
    trap 'exit 0' INT TERM HUP
    [ -x "$EIPS" ] && [ -w "$RTC" ] && [ -w "$POWER" ] || fail "missing Paperwhite display/RTC/suspend interfaces"
    grep -qw mem "$POWER" || fail "suspend-to-RAM unavailable"
    saved_wifi=$(property com.lab126.cmd wirelessEnable)
    saved_light=$(property com.lab126.powerd flIntensity)
    saved_saver=$(property com.lab126.powerd preventScreenSaver)
    case "$saved_wifi:$saved_saver" in 0:0|0:1|1:0|1:1) ;; *) fail "unreadable Wi-Fi or screensaver state";; esac
    case "$saved_light" in ''|*[!0-9]*) fail "unreadable frontlight level";; esac
    rm -f "$STATE/STOP"
    changed=yes
    setprop com.lab126.powerd preventScreenSaver 1
    setprop com.lab126.powerd flIntensity 0
    stop framework
    framework=yes
    setprop com.lab126.cmd wirelessEnable 0
    last_quarter=
    log "native session started"
    while [ ! -f "$STATE/STOP" ]; do
        # Bound logs across a long wall installation.
        if [ "$(wc -c < "$STATE/session.log")" -gt 65536 ]; then
            mv "$STATE/session.log" "$STATE/previous.log"
            : > "$STATE/session.log"
        fi
        setprop com.lab126.powerd flIntensity 0
        now=$(date +%s)
        deadline=$(((now/60+1)*60))
        quarter=$((now/900))
        "$RENDER" -offline -state "$STATE" -output "$LOCK/frame.png" 2>>"$STATE/session.log"
        "$EIPS" -g "$LOCK/frame.png"
        if [ "$quarter" != "$last_quarter" ] && [ $((deadline-$(date +%s))) -ge 15 ]; then
            refresh_weather "$deadline"
            last_quarter=$quarter
        fi
        early=0
        while [ ! -f "$STATE/STOP" ]; do
            remain=$((deadline-$(date +%s)))
            [ "$remain" -gt 0 ] && [ "$remain" -le 60 ] || break
            if [ "$remain" -lt 5 ]; then sleep "$remain"; break; fi
            suspend_until "$deadline"
            if [ $((deadline-$(date +%s))) -gt "$TOUCH_WAIT" ]; then
                # Manual wake opens an exit gesture window. Unattended early wakes re-arm.
                if "$RENDER" exit-tap; then log "returning to reader"; return 0; fi
                early=$((early+1))
                [ "$early" -lt 3 ] || fail "repeated premature wakes; returning to reader"
            fi
        done
    done
}
