# Native Hafenhotel for Paperwhite 3

The native edition occupies the full 1072 × 1448 panel. It draws Hamburg time, temperature, three forecast days, sunrise and sunset, a daily mindfulness quote and the hotel illustration. The Kindle fetches its own weather over Wi-Fi. The Mac can be off.

**The clock wakes the Kindle each minute.** It reads device time, converts it to Europe/Berlin and draws the current hours and minutes from cached data. Allow a few seconds for resume, rendering and the physical E Ink refresh. Set the Kindle’s system clock correctly. The weather and artwork refresh on startup and each quarter hour. Near a minute boundary the initial fetch can move to the next tick. The screen retains its last frame while the CPU is suspended. Battery life for this minute cadence needs measurement on hardware.

## Requirements and installation

This package targets a Paperwhite 3 (seventh generation, ARMv7) on 5.16.2.1.1 with **a working KUAL homebrew launcher**. A stock Kindle cannot launch this extension. The package writes application files to user storage. Start it manually after a device restart.

1. Download the [native ZIP](https://thorbenwoelk.github.io/hafenhotel/native/hafenhotel-pw3.zip). A [SHA-256 checksum](https://thorbenwoelk.github.io/hafenhotel/native/hafenhotel-pw3.zip.sha256) is provided alongside it.
2. Unzip on a computer. Copy the enclosed **extensions/hafenhotel** folder to **extensions/hafenhotel** on the Kindle USB volume. Preserve any other extensions and the app's existing state directory on upgrades.
3. Safely eject and disconnect USB for a battery-powered suspend test. Join a Wi-Fi network on the Kindle first so it remembers the network.
4. In KUAL open **Hafenhotel Hamburg → Hafenuhr starten**. Allow the first connection time. The clock displays immediately with placeholders or cached weather while the device fetches the forecast.
5. Let two minutes pass, then wait across a quarter hour. Check the advancing clock, lack of address bar and weather timestamp. Provider timestamps may repeat between polls. For a physical wake check, compare observations with the timestamps in the session log.

**Returning to the reader.** While the dashboard is sleeping, press Power between minute ticks, then tap the panel during the five-second early-wake window. If you catch the scheduled refresh instead, wait a few seconds and try again. A `state/STOP` file also ends the session at the next check. Restarting the device returns to the standard reader. The app restores the previous wireless, frontlight and screensaver properties when it exits normally. If the older browser setup's `TESTD_PREVENT_SCREENSAVER` marker is still installed, remove it from the USB root and restart when you want normal stock-reader sleep behavior.

## Data and power

- Each weather window allows up to 25 seconds to connect and up to 22 seconds total for HTTPS. Both waits are bounded by the next clock tick. Wi-Fi is disabled before suspend. TLS uses certificate verification, the system trust store and an embedded ISRG Root X1 certificate.
- Open-Meteo supplies Hamburg weather directly. GitHub Pages hosts the artwork, German labels and quotes. Changes to those assets can arrive over Wi-Fi. Changes to the native binary or power logic require installing a new ZIP. The native client never executes downloaded theme content.
- The last valid weather and theme are retained across failures. A cached frame includes the weather timestamp. Conditions older than two hours are suppressed. With an empty cache and no network, you still get time, artwork, date and quote.
- The app checks that the RTC alarm reads back before each suspend. If the slot is already occupied, it preserves that alarm and returns to the reader. Repeated premature wakes or suspend failures end the session. Diagnostic messages are kept in `extensions/hafenhotel/state/session.log`. A power-button wake near a scheduled tick is treated as a normal clock wake.
- The 16-level, 8-bit grayscale PNG goes directly to the Kindle's display tool. It uses stock display and power interfaces available to the launcher. The web dashboard stays available at its existing bookmark.

## Building and testing

Use Python 3.9+ with the repository requirements, Go 1.23.12 and `zip`. Newer Go releases raised the Linux kernel minimum. The Paperwhite 3 runs Linux 3.0.35. [Go minimum requirements](https://go.dev/wiki/MinimumRequirements)

From the repository root:

```sh
python3 -m pip install -r requirements.txt
sh native/build.sh
(cd native && go vet ./... && go test ./...)
python3 native/test_session.py
```

The ZIP, checksum and theme are in `dist/pw3/`. For a host preview, run `go run . -state /tmp/hafenhotel-preview -output /tmp/hafenhotel.png` from `native/` after building the generated assets. Pass `-offline` to exercise the cache. The Pages workflow also runs the packaged ARM binary under QEMU and inspects the PNG. The virtual RTC tests cover clock and Wi-Fi cadences, unavailable Wi-Fi, an occupied alarm, suspend failure and early wake/exit. Actual suspend, electrical consumption and physical E Ink timing require a homebrew-enabled PW3.

The original project for this hardware documents the separate real-time wake alarm and panel. [Paperwhite Weather architecture](https://estcarisimo.github.io/paperwhite-weather/ARCHITECTURE/)
