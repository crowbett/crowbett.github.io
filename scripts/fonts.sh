#!/usr/bin/env bash
# Rebuilds web/assets/fonts from google/fonts at a pinned commit (docs/design.md §Type).
set -euo pipefail

rev=659809eda7ec80537c26fcc286990c183a71dab0
base="https://raw.githubusercontent.com/google/fonts/$rev/ofl"
venv="${XDG_CACHE_HOME:-$HOME/.cache}/crowbett-fonts/venv"
out="$(cd "$(dirname "$0")/.." && pwd)/web/assets/fonts"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

if [ ! -x "$venv/bin/pyftsubset" ]; then
  python3 -m venv "$venv"
  "$venv/bin/pip" install -q "fonttools[woff]==4.67.0"
fi

fetch() { # dir file sha256
  curl -fsSLg -o "$work/$2" "$base/$1/$2"
  echo "$3  $work/$2" | shasum -a 256 -c --quiet
}
fetch geist 'Geist[wght].ttf' 73894e0448cae90a92b6c2f8732b7bb9acb7b94c418bff559dad4a18e1de9659
fetch geistmono 'GeistMono[wght].ttf' d00e590b8eb3a59acc329b2d044fd143ae935090b7da33199ebee27cc7de8196
curl -fsSL -o "$out/OFL-geist.txt" "$base/geist/OFL.txt"
curl -fsSL -o "$out/OFL-geist-mono.txt" "$base/geistmono/OFL.txt"

unicodes='U+0020-007E,U+00A0,U+00A9,U+00B1,U+00B5,U+00B7,U+00D7,U+2013,U+2014,U+2018,U+2019,U+201C,U+201D,U+2026,U+2190-2193,U+2212,U+2264,U+2265'

build() { # source name axes...
  local src="$1" name="$2"
  shift 2
  "$venv/bin/fonttools" varLib.instancer -q -o "$work/$name.ttf" "$work/$src" "$@"
  "$venv/bin/pyftsubset" "$work/$name.ttf" --output-file="$out/$name.woff2" --flavor=woff2 \
    --unicodes="$unicodes" --layout-features=kern,liga,tnum,zero,ss01 --no-hinting --name-IDs='*'
}
build 'Geist[wght].ttf' geist-400 wght=400
build 'Geist[wght].ttf' geist-600 wght=600
build 'GeistMono[wght].ttf' geist-mono wght=400:600

wc -c "$out"/*.woff2
