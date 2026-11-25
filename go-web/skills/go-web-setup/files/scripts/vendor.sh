#!/bin/sh
# Downloads each pinned file in assets/vendor/SOURCES ("<sha256> <file> <url>") and checks its checksum. The files
# are committed; run this only to add or upgrade one (change its line, run, commit both).
set -eu
cd assets/vendor
while read -r sum file url; do
  case "$sum" in ''|'#'*) continue ;; esac
  if [ -f "$file" ] && echo "$sum  $file" | shasum -a 256 -c - >/dev/null 2>&1; then continue; fi
  curl -fsSL -o "$file.tmp" "$url"
  if ! echo "$sum  $file.tmp" | shasum -a 256 -c - >/dev/null 2>&1; then
    echo "checksum mismatch for $file ($url): got $(shasum -a 256 "$file.tmp" | cut -d' ' -f1)" >&2
    rm -f "$file.tmp"; exit 1
  fi
  mv "$file.tmp" "$file"; echo "vendored $file"
done < SOURCES
