"""Pack renders into WebP. Usage: python pack.py STILLS_DIR FRAMES_DIR OUT_DIR"""
import sys, glob, os
from PIL import Image
stills, frames, out = sys.argv[1:4]; COLS = 8; CELL = 232
os.makedirs(out, exist_ok=True)
for f in glob.glob(stills + "/*.png"):
    n = os.path.basename(f)[:-4]; im = Image.open(f).convert("RGBA"); im.thumbnail((320, 320) if n not in ("ground", "podium") else (720, 720), Image.LANCZOS); im.save(f"{out}/{n}.webp", quality=84, method=6)
for d in sorted(glob.glob(frames + "/*/")):
    n = os.path.basename(d[:-1]); fs = sorted(glob.glob(d + "*.png"))
    if n == "ground":
        for i, f in enumerate(fs): im = Image.open(f).convert("RGBA"); im.save(f"{out}/ground-{i}.webp", quality=84, method=6)
        continue
    ims = [Image.open(f).convert("RGBA") for f in fs]; w, h = ims[0].size; k = 1 if n == "podium" else CELL / w; w, h = round(w * k), round(h * k)
    S = Image.new("RGBA", (COLS * w, -(-len(ims) // COLS) * h))
    for i, im in enumerate(ims): S.paste(im.resize((w, h), Image.LANCZOS), ((i % COLS) * w, i // COLS * h))
    S.save(f"{out}/{n}-reel.webp", quality=80, method=6); print(n, len(ims), S.size)
