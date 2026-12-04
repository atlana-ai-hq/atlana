#!/usr/bin/env bash
# Writes every logo PNG from the two SVG sources in docs/assets.
# Needs rsvg-convert (librsvg) and ImageMagick's magick. Running it twice
# changes no bytes: PNG time chunks are left out.
set -euo pipefail

cd "$(dirname "$0")/../docs/assets"

for tool in rsvg-convert magick; do
  command -v "$tool" >/dev/null || { echo "logo-export: $tool is not installed" >&2; exit 1; }
done

dark='#0b0820'
# Strip time and text chunks so the output is byte-for-byte stable.
png_opts=(-strip -define png:exclude-chunks=date,time,tEXt,zTXt,iTXt)

render() { # render <svg> <size> <out>
  rsvg-convert -w "$2" -h "$2" "$1" | magick - "${png_opts[@]}" "PNG32:$3"
}

# 16 and 32 px use the simplified mark; noise turns to mud that small.
for s in 16 32; do render logo-small.svg "$s" "logo-$s.png"; done
for s in 64 128 256 512 1024; do render logo.svg "$s" "logo-$s.png"; done

# The README shows logo.png; keep it as the 256 px render.
cp logo-256.png logo.png

# iOS fills transparency with black, so the touch icon gets the dark backdrop.
rsvg-convert -w 160 -h 160 logo.svg |
  magick -size 180x180 "xc:$dark" - -gravity center -composite "${png_opts[@]}" PNG24:apple-touch-icon.png

# Social preview (1200x630): the mark centred on the dark backdrop.
rsvg-convert -w 520 -h 520 logo.svg |
  magick -size 1200x630 "xc:$dark" - -gravity center -composite "${png_opts[@]}" PNG24:social.png

echo "logo-export: wrote $(ls logo-*.png logo.png apple-touch-icon.png social.png | wc -l | tr -d ' ') files"
