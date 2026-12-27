#!/usr/bin/env bash
set -euo pipefail

into="${1:?Usage: deploy/commentary-voice.sh DIR}"
name=kokoro-multi-lang-v1_0
from="https://github.com/k2-fsa/sherpa-onnx/releases/download/tts-models/$name.tar.bz2"

if [ -e "$into" ]; then
  echo "$into is already there. Move it away first." >&2
  exit 1
fi
mkdir -p "$(dirname "$into")"
work="$(mktemp -d "$(dirname "$into")/.new-XXXX")"
trap 'rm -rf "$work"' EXIT

curl -fL --retry 3 -o "$work/voice.tar.bz2" "$from"
tar -xjf "$work/voice.tar.bz2" -C "$work"
mkdir "$work/voice"
mv "$work/$name"/{model.onnx,voices.bin,tokens.txt,lexicon-us-en.txt,espeak-ng-data,LICENSE} "$work/voice/"
cd "$work/voice"
find . -type f -printf '%P\0' | sort -z | xargs -0 sha256sum >"$work/SHA256SUMS"
mv "$work/SHA256SUMS" .
chmod -R u=rwX,go=rX .
mv "$work/voice" "$into"
echo "Commentary voice ready in $into"
