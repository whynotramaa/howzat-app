#!/usr/bin/env bash
set -euo pipefail

into="${1:?Usage: deploy/speech-model.sh DIR}"
howzat="$(cd "$(dirname "$0")/.." && pwd)/bin/howzat"
name=sherpa-onnx-nemo-parakeet-tdt-0.6b-v2-int8
from="https://github.com/k2-fsa/sherpa-onnx/releases/download/asr-models/$name.tar.bz2"

mkdir -p "$into"
into="$(cd "$into" && pwd)"
work="$(mktemp -d "$into/.new-XXXX")"
trap 'rm -rf "$work"' EXIT

curl -fL --retry 3 -o "$work/model.tar.bz2" "$from"
tar -xjf "$work/model.tar.bz2" -C "$work"
cd "$work/$name"
for part in encoder decoder joiner; do
  mv "$part.int8.onnx" "$part.onnx"
done
"$howzat" phrases >hotwords.txt
sha256sum encoder.int8.weights ./*.onnx tokens.txt bpe.vocab hotwords.txt | sed 's# \./# #' >SHA256SUMS
chmod 644 encoder.int8.weights ./*.onnx tokens.txt bpe.vocab hotwords.txt SHA256SUMS
mv -f "$work/$name"/{encoder.int8.weights,*.onnx,tokens.txt,bpe.vocab,hotwords.txt,SHA256SUMS} "$into/"
echo "Speech model ready in $into"
