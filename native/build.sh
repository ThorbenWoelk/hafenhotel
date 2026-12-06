#!/bin/sh
# Produce an ARMv7 KUAL extension and its matching data-only Pages theme.
set -eu
root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"
"${PYTHON:-python3}" native_theme.py
export GOTOOLCHAIN=local
case "$(go env GOVERSION)" in go1.23.12) ;; *) echo "Build with Go 1.23.12 for PW3 Linux 3.0.35" >&2; exit 1;; esac
out="$root/dist/pw3"
stage=$(mktemp -d)
cleanup() { "${PYTHON:-python3}" -c 'import shutil, sys; shutil.rmtree(sys.argv[1])' "$stage"; }
trap cleanup EXIT
pkg="$stage/extensions/hafenhotel"
mkdir -p "$out" "$pkg/licenses"
cp native/package/* "$pkg/"
cp native/README.md "$stage/README.md"
cd native
CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 go build -mod=readonly -trimpath -ldflags='-s -w' -o "$pkg/hafenhotel" .
image_module=$(go list -m -f '{{.Dir}}' golang.org/x/image)
text_module=$(go list -m -f '{{.Dir}}' golang.org/x/text)
cp "$(go env GOROOT)/LICENSE" "$pkg/licenses/go.txt"
cp "$image_module/LICENSE" "$pkg/licenses/x-image.txt"
cp "$text_module/LICENSE" "$pkg/licenses/x-text.txt"
cp "$image_module/font/gofont/ttfs/README" "$pkg/licenses/go-fonts.txt"
cp assets/theme.json "$out/theme.json"
# zip to a new file rather than retaining removed entries when rebuilding an existing package.
(cd "$stage" && zip -q -X -r package.zip extensions README.md)
mv "$stage/package.zip" "$out/hafenhotel-pw3.zip"
"${PYTHON:-python3}" - "$out" <<'PY'
from pathlib import Path
import hashlib, sys
directory = Path(sys.argv[1])
file = directory / "hafenhotel-pw3.zip"
(directory / (file.name + ".sha256")).write_text(hashlib.sha256(file.read_bytes()).hexdigest() + "  " + file.name + "\n")
PY
