# Hafenhotel Hamburg

A Christmas harbour hotel doubles as a hallway weather board for a seventh-generation Kindle Paperwhite. It shows Hamburg local time, current conditions, three forecast days, sunrise, sunset and a daily mindfulness quote.

## Native fullscreen edition

For a homebrew-enabled Paperwhite 3, the native client wakes every minute for the Hamburg clock, uses Wi-Fi for weather every 15 minutes and suspends between ticks. It paints the complete E Ink panel directly. [Native package and operating instructions](native/README.md)

## Bookmark on the Kindle

Open [Hafenhotel Hamburg](https://thorbenwoelk.github.io/hafenhotel/) on the Kindle and bookmark the page. GitHub Pages hosts it under the CV domain as a separate project. Anyone with the URL can open it. The page asks search engines to skip indexing.

Push changes to `main` in this repository. The **Publish hallway dashboard** workflow builds the standalone page and deploys it to the same URL. Reload that bookmark to pick up the new version. Clock, quote and weather updates run on the Kindle between deployments.

## USB edition

The standalone edition contains the page, artwork, clock and seven rotating quotes in one HTML file. The Kindle fetches the Hamburg forecast directly from Open-Meteo over Wi-Fi every 15 minutes and advances the clock every minute. After a failed weather request it retries after one minute and labels the last weather timestamp. Browser storage, when available, preserves the last forecast across a reload. The host used to build or copy the file can be switched off.

Build the file from the repository root with Python 3.9+ and Pillow. This Mac already has Pillow available to `/usr/bin/python3`.

```sh
/usr/bin/python3 build_standalone.py
```

For a fresh Python environment, install `requirements.txt` and run the build with that environment's Python. The output is `dist/hafenhotel.html`. Copy it to the top level of the Kindle's USB volume, eject the Kindle and open this address in its web browser. Bookmark it for subsequent starts.

```text
file:///mnt/us/hafenhotel.html
```

Keep Wi-Fi, images and JavaScript enabled. Both local file access and direct HTTPS weather requests need testing on the physical device with firmware 5.16.2.1.1. A developer documented local HTML on an earlier firmware for this Paperwhite generation. The standalone edition also works from a static web host. [Paperwhite local HTML notes](https://github.com/martin-at-ipal/kindle-web-tools)

## Device status

- Target hardware is the 2015 Kindle Paperwhite 3, 1072 × 1448 pixels. The photographed Mac-rendered edition confirms that the artwork, large clock and three-day forecast are readable on the physical Kindle.
- The stock browser keeps its address bar visible. The native edition provides a separate fullscreen path for devices with a working homebrew launcher. This firmware reports more vertical space than it actually displays. [Device-specific browser measurements](https://thorgalle.me/notes/documentation-for-the-kindle-browser)
- The empty `TESTD_PREVENT_SCREENSAVER` file was placed at the top level of the Kindle USB volume. This keep-awake option requires a restart. A user reported success on this exact firmware. Unattended operation still needs confirmation on this unit. [Keep-awake instructions](https://github.com/matopeto/kindle-weather-dashboard/issues/16)
- The earlier sideloaded Hafenhotel book is a dated sleep-screen snapshot. The live dashboard runs in the web browser.

## Optional Mac service

The login service on the development Mac runs this checkout. Its Wi-Fi address uses the Mac’s local IP and port 8784. The root URL serves the standalone HTML. Once loaded, it updates directly from the weather provider. Opening that HTTP bookmark again requires the Mac to be awake. The local-file bookmark above avoids that dependency.

```sh
DASHBOARD_PYTHON=/usr/bin/python3 /usr/bin/python3 install_service.py
```

The installer rebuilds the page and registers `local.hamburg-hallway` with launchd. It binds to the IPv4 address of `en0` on port 8784. Re-run it after editing the templates or Python source. Weather cache and service logs for the Mac renderer live under `~/Library/Application Support/HamburgHallway/`.

| Path | Purpose |
| --- | --- |
| `/` | Standalone client over HTTP |
| `/kindle` | Original image-based client, requests a new frame from the Mac every minute |
| `/frame.png` | Current 1072 × 1200 grayscale image rendered using the Mac's fonts |
| `/web` | Colour HTML layout |
| `/board.json` | Display fields from the Mac weather cache |

## Editing

Change the standalone layout and device-side refresh logic in `standalone/template.html`. The build reuses the Hamburg weather URL, weather codes and quotes from `dashboard.py`. The grayscale hotel artwork comes from `hotel.jpg`; its original illustration and generation prompt are in `artwork/`. Edit `poster.py` for the Mac-rendered image edition.

To check independence, open the local file, verify that it shows a fresh weather timestamp, then disconnect the Mac while leaving the Kindle on Wi-Fi. The clock should advance at the next minute and the weather timestamp should advance on a later provider update. Reload the local bookmark with the Mac still offline to check recovery.
