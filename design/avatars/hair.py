import math

from brush import both, mirror, sample

LINES = {
    "round": [(121, 140), (128, 122), (138, 111), (156, 105), (178, 103), (200, 104)],
    "straight": [(121, 140), (127, 120), (135, 109), (152, 107), (176, 107), (200, 107)],
    "peak": [(121, 140), (127, 119), (137, 104), (156, 99), (180, 103), (200, 110)],
    "receding": [(121, 138), (125, 114), (134, 92), (150, 84), (174, 92), (200, 98)],
    "high": [(121, 134), (126, 110), (138, 92), (158, 84), (180, 82), (200, 82)],
    "low": [(121, 146), (128, 130), (138, 121), (156, 116), (178, 115), (200, 116)],
    "bangs": [(121, 152), (128, 140), (138, 133), (156, 130), (178, 128), (200, 129)],
}


def hairline(art):
    line = art.spec.get("line", "round")
    if isinstance(line, tuple):
        name, lift = line
    else:
        name, lift = line, 0
    left = [(x, y - lift * min(1, (x - 118) / 24)) for x, y in LINES[name]]
    return left + mirror(left[:-1])[::-1]


def outline(art, height, wide, lump, lean, bumps=9, square=0.72):
    points = []
    for i in range(33):
        t = i / 32
        angle = math.pi * (1 - t)
        rise = math.sin(angle)
        x = 200 + 84 * wide * math.copysign(abs(math.cos(angle)) ** 0.82, math.cos(angle)) + lean * rise * 14
        y = 142 - (142 - height) * rise ** square
        swell = lump * (abs(math.sin(t * math.pi * bumps + 0.6)) - 0.5) * (0.35 + rise * 0.65)
        points.append((x + math.cos(angle) * swell, y - rise * swell))
    return [(118, 152)] + points + [(282, 152)]


def at(line, t):
    t = max(0, min(1, t)) * (len(line) - 1)
    k = min(int(t), len(line) - 2)
    return tuple(line[k][c] + (line[k + 1][c] - line[k][c]) * (t - k) for c in (0, 1))


def guides(line, top, lean, count=11, curl=0.2):
    line, top = sample(line, 8), sample(top, 4)
    result = []
    for i in range(count):
        t = i / (count - 1)
        shift = lean * math.sin(math.pi * min(1, max(0, t))) ** 0.6
        root, tip = at(line, t), at(top, t + shift)
        dx, dy = tip[0] - root[0], tip[1] - root[1]
        side = curl * (1 if lean >= 0 else -1)
        a = (root[0] + dx * 0.3 - dy * side * 0.1 - lean * 34, root[1] + dy * 0.42)
        b = (root[0] + dx * 0.68 - lean * 18, root[1] + dy * 0.8)
        result.append([root, a, b, tip])
    return result


def paint(art, shape, lanes, thick=1, gloss=1, jitter=2):
    color, dark, mid, bright = art.shades
    art.fill(shape, color)
    art.clip("hair", shape)
    art.oval(196, 78, 62, 24, mid[0], 0.5 * gloss, "hair", 12)
    for group in lanes:
        share = len(group) / 11
        art.flow(group, int(130 * share), dark, 2.2 * thick, 0.95, 0, 1, jitter)
        art.flow(group, int(66 * share), mid, 1.5 * thick, 0.82, 0.12, 0.82, jitter)
        art.flow(group, int(32 * share * gloss) + 1, bright, 1.1, 0.7, 0.22, 0.6, jitter)


def edges(art, line, top, way=0, stray=45, soft=1):
    color = art.shades[0]
    middle = line[3:-3]
    art.fringe(middle, lambda x, y: (way, 0.8), int(110 * soft), 3.2, 0.8, color)
    art.fringe(line[:4], lambda x, y: (0.6, 0.7), 50, 3.4, 0.8, color)
    art.fringe(line[-4:], lambda x, y: (-0.6, 0.7), 50, 3.4, 0.8, color)
    if stray:
        art.fringe(top[4:-4], lambda x, y: ((x - 200) / 150, -0.6), stray, 4.5, 0.8, color)


def swept(art):
    spec = art.spec
    line = hairline(art)
    lean = spec.get("lean", 0.12)
    top = outline(art, spec.get("height", 34), spec.get("wide", 1), spec.get("lump", 4), lean * 4)
    if spec.get("knot"):
        knot(art, spec["height"])
    paint(art, top + line[::-1], [guides(line, top, lean)], 1, spec.get("gloss", 1))
    edges(art, line, top, 0.1 if lean > 0 else -0.1)


def knot(art, height):
    color, dark, mid, bright = art.shades
    middle = height - 6
    shape = [(200 + 25 * math.cos(k * math.pi / 6), middle + 17 * math.sin(k * math.pi / 6)) for k in range(12)]
    art.fill(shape, color)
    art.clip("knot", shape)
    lanes = [[(176, middle + 8), (184, middle - 12 + k * 5), (212, middle - 12 + k * 6), (225, middle + 6)] for k in range(5)]
    art.flow(lanes, 34, dark, 2, 0.9, 0, 1, 1.5, "knot")
    art.flow(lanes, 18, mid, 1.4, 0.85, 0.1, 0.9, 1.5, "knot")
    art.flow(lanes, 6, bright, 1, 0.7, 0.2, 0.6, 1.5, "knot")
    art.fringe(shape, lambda x, y: ((x - 200) / 30, (y - middle) / 24), 40, 4, 0.8, color)


def parted(art):
    spec = art.spec
    line = hairline(art)
    part = spec.get("part", 0.25)
    top = outline(art, spec.get("height", 38), spec.get("wide", 1.02), spec.get("lump", 3), 0)
    rows, crest = sample(line, 8), sample(top, 4)
    root, summit = at(rows, part), at(crest, part + (0.07 if part < 0.5 else -0.07))
    shape = top + line[::-1]
    color, dark, mid, bright = art.shades

    def across(end):
        group = []
        for k in range(8):
            s = k / 7
            stop = part + (end - part) * (0.55 + 0.45 * s)
            points = [(root[0] + (summit[0] - root[0]) * s, root[1] + (summit[1] - root[1]) * s)]
            for along in (0.3, 0.65, 1):
                t = part + (stop - part) * along
                near, far = at(rows, t), at(crest, t)
                level = s * (1 if along < 1 else 0.35) + (0.16 * (1 - s) if along < 1 else 0)
                points.append(tuple(near[c] + (far[c] - near[c]) * level for c in (0, 1)))
            group.append(points)
        return group

    art.fill(shape, color)
    art.clip("hair", shape)
    art.oval(200, 78, 62, 24, mid[0], 0.45, "hair", 12)
    for end, amount in ((0, int(150 * part) + 20), (1, int(150 * (1 - part)) + 20)):
        group = across(end)
        art.flow(group, amount, dark, 2.3, 0.95, 0, 1, 2)
        art.flow(group, amount // 2, mid, 1.5, 0.8, 0.08, 0.85, 2)
        art.flow(group, amount // 4, bright, 1.1, 0.65, 0.2, 0.6, 2)
    art.ink([root, ((summit[0] + root[0]) / 2, (summit[1] + root[1]) / 2), summit], 2.6, art.tone[2], 0.1, 0.6, "hair", 0.8)
    edges(art, line, top, 0.15 if part < 0.5 else -0.15)


def spiky(art):
    spec = art.spec
    line = hairline(art)
    line_rows = sample(line, 8)
    height, reach = spec.get("height", 34), spec.get("lump", 9)
    base = sample(outline(art, height + 6, spec.get("wide", 1), 0, 0), 4)
    top = [(118, 152)]
    count = 13
    for i in range(count):
        t = (i + 0.5) / count
        left, tip, right = at(base, t - 0.5 / count), at(base, t + 0.012), at(base, t + 0.5 / count)
        away = math.pi * (1 - t)
        size = reach * art.random.uniform(0.7, 1.15) * (0.45 + 0.55 * math.sin(away))
        top += [left + (1,), (tip[0] + math.cos(away) * size, tip[1] - math.sin(away) * size)]
    top += [right + (1,), (282, 152)]
    art.fill(top + line[::-1], art.shades[0])
    art.clip("hair", top + line[::-1])
    plain = [p[:2] for p in top]
    lanes = guides(line, outline(art, height - 2, spec.get("wide", 1), 0, 0), spec.get("lean", 0.03), 13, 0)
    paint(art, top + line[::-1], [lanes], 1.05, spec.get("gloss", 1), 2.6)
    edges(art, line, plain, 0.05, 0)


def fringe_cut(art):
    spec = art.spec
    line = hairline(art)
    lean = spec.get("lean", 0.1)
    top = outline(art, spec.get("height", 40), spec.get("wide", 1.02), spec.get("lump", 4), 0)
    teeth = []
    rows = sample(line, 8)
    count = 11
    for i in range(count):
        t = 0.1 + 0.8 * i / (count - 1)
        root = at(rows, t)
        teeth += [(root[0], root[1] - 4, 1), (root[0] + 5 + lean * 20, root[1] + spec.get("ragged", 7) * art.random.uniform(0.6, 1.2))]
    lower = [line[0], line[1]] + teeth + [line[-2], line[-1]]
    lanes = [[tip, (tip[0] - lean * 30, tip[1] + (root[1] - tip[1]) * 0.4), (root[0] - lean * 50, tip[1] + (root[1] - tip[1]) * 0.75), (root[0], root[1] + 8)] for root, _, _, tip in guides(line, top, lean)]
    paint(art, top + lower[::-1], [lanes], 1, spec.get("gloss", 1))
    edges(art, line, top, lean, 40, 0.3)


def cropped(art):
    spec = art.spec
    line = hairline(art)
    top = outline(art, spec.get("height", 48), spec.get("wide", 0.99), 0, 0, 9, 0.95)
    color, dark, mid, bright = art.shades
    shape = top + line[::-1]
    solid = spec.get("gloss", 1)
    art.fill(shape, color, solid)
    art.clip("hair", shape)
    art.oval(194, 74, 52, 16, mid[1], 0.45, "hair", 8)
    lines = {0: [], 1: []}
    for _ in range(1500):
        x, y = art.random.uniform(112, 288), art.random.uniform(40, 150)
        lean = (x - 200) / 90
        lines[art.random.random() < 0.35].append([(x, y), (x + lean, y - 1.4), (x + lean * 2, y - 2.6)])
    art.strands(lines[0], dark[0], 1.1, "hair", 0.8)
    art.strands(lines[1], mid[1], 0.9, "hair", 0.75)
    edges(art, line, top, 0, 0, 0.8)


def lock(art, x, y, face, turn, size, colors, clip="hair"):
    dark, mid, bright = colors

    def ring(offset, cut=6):
        points = [(-13 + offset * 0.35, 9), (-11 + offset * 0.55, -1), (-3 + offset * 0.5, -8 + offset * 0.75), (7 - offset * 0.15, -6 + offset * 0.75), (10 - offset * 0.55, 2 + offset * 0.2), (5 - offset * 0.45, 7 - offset * 0.25)][:cut]
        return [(x + face * size * (u * math.cos(turn) - v * math.sin(turn)), y + size * (u * math.sin(turn) + v * math.cos(turn))) for u, v in points]

    art.ink(ring(4), 11 * size, dark[0], 0.4, 0.5, clip)
    for offset, color, width in ((0, dark[1], 2.4), (2, mid[0], 2), (4, dark[2], 2), (6, mid[1], 1.6), (8, dark[1], 2)):
        art.ink(ring(offset), width * size, color, 0.35, 0.5, clip)
    art.ink(ring(2.6, 5)[1:4], 1.2, bright[0], 0.45, 0.45, clip, 0.8)


def curls(art, area, size, clip="hair", shades=None):
    left, right, top, bottom = area
    placed = []
    for _ in range(int(4200 / size)):
        x, y = art.random.uniform(left, right), art.random.uniform(top, bottom)
        if all((x - p) ** 2 / 1.25 + (y - q) ** 2 > 270 * size * size for p, q in placed):
            placed.append((x, y))
    for x, y in sorted(placed, key=lambda p: p[1]):
        face = 1 if x > 196 else -1
        if art.random.random() < 0.22:
            face = -face
        lock(art, x, y, face, art.random.uniform(-0.35, 0.35), size * art.random.uniform(0.95, 1.2), shades or art.shades[1:], clip)


def curly(art):
    spec = art.spec
    line = hairline(art)
    size = spec.get("lump", 1)
    top = outline(art, spec.get("height", 34), spec.get("wide", 1.06), 7 * size, 0, 11)
    wavy = [(x, y + (4 if i % 2 else -2) * size) if 2 < i < len(line) - 3 else (x, y) for i, (x, y) in enumerate(line)]
    shape = top + wavy[::-1]
    art.fill(shape, art.shades[0])
    art.clip("hair", shape)
    reach = 96 * spec.get("wide", 1.06)
    curls(art, (200 - reach, 200 + reach, spec.get("height", 34) - 4, 152), size)
    art.fringe(wavy, lambda x, y: (0.5, 0.6), 50, 4, 0.8, art.shades[0])


def dreads(art):
    spec = art.spec
    line = hairline(art)
    top = outline(art, spec.get("height", 40), 1.04, 4, 0)
    art.fill(top + line[::-1], art.shades[0])
    lanes = guides(line, top, 0.02, 15, 0)
    color, dark, mid, bright = art.shades
    for points in lanes:
        rope(art, points, 11, dark, mid, bright)


def rope(art, points, width, dark, mid, bright):
    art.ink(points, width + 2, dark[0], 0.12, 0.12)
    art.ink(points, width, dark[2], 0.12, 0.12)
    line = sample(points, 7)
    for i in range(1, len(line) - 1):
        (x, y), (nx, ny) = line[i], line[i + 1]
        dx, dy = nx - x, ny - y
        size = math.hypot(dx, dy) or 1
        ax, ay = -dy / size * width * 0.42, dx / size * width * 0.42
        art.ink([(x - ax, y - ay), (x + dx * 0.5, y + dy * 0.5), (x + ax + dx * 0.4, y + ay + dy * 0.4)], 1.5, mid[i % 2], 0.4, 0.4, None, 0.85)


def shaved(art):
    art.soft(both([(200, 30), (150, 42), (114, 90), (106, 140), (108, 172), (124, 170), (127, 130), (138, 98), (164, 78), (200, 74)]), art.shades[0], art.spec.get("gloss", 0.28), 8, "face")
    art.glow(184, 82, (40, 24), art.tone[3], 0.75, "face")
    art.oval(178, 72, 15, 5, "#FFFFFF", 0.26, "face", 3)
    if art.spec.get("tuft"):
        shape = [(160, 84), (176, 72), (200, 68), (224, 72), (240, 84), (234, 98), (218, 109), (200, 115), (182, 109), (166, 98)]
        art.soft(shape, art.shades[0], 0.85, 2, "face")
        art.fringe(shape, lambda x, y: (0, 0.8), 160, 4, 1, art.shades[0], "face")


STYLES = {
    "quiff": swept, "swept": swept, "part": parted, "spiky": spiky, "fringe": fringe_cut,
    "crop": cropped, "curly": curly, "dreads": dreads, "shaved": shaved,
}


def crown(art):
    if art.spec["wear"] == "patka":
        return
    STYLES[art.spec["style"]](art)


def long_back(art):
    back = art.spec.get("back")
    if not back:
        return
    color, dark, mid, bright = art.shades
    if back == "dreads":
        for index, turn in enumerate((list, mirror)):
            for i in range(6):
                x = 128 - i * 7
                rope(art, turn([(x + 10, 150), (x - 2, 210), (x - 6 + i, 262), (x + 2 - i, 318 - i * 9)]), 12, dark, mid, bright)
        return
    drop, wide = {"mullet": (300, 96), "long": (330, 104), "bob": (262, 102), "curls": (318, 116)}[back]
    side = [(200, 60), (140, 74), (200 - wide, 130), (196 - wide, 190), (198 - wide, 240), (206 - wide, drop - 14), (222 - wide, drop), (150, drop - 8), (200, drop - 20)]
    shape = side + mirror(side)[::-1][1:-1]
    art.fill(shape, color)
    art.clip("back", shape)
    if back == "curls":
        curls(art, (80, 320, 100, drop), 1.05, "back")
        art.fringe([p for p in side[2:8]], lambda x, y: (-0.6, 0.4), 60, 7, 1.4, color)
        art.fringe(mirror(side[2:8]), lambda x, y: (0.6, 0.4), 60, 7, 1.4, color)
        return
    for turn in (list, mirror):
        lanes = [turn(p) for p in ([(206 - wide, 120), (198 - wide, 180), (202 - wide, 240), (208 - wide, drop)], [(126, 120), (116, 180), (120, 240), (134, drop)], [(150, 130), (140, 190), (142, 250), (154, drop)])]
        art.flow(lanes, 60, dark, 2.2, 0.95, 0, 1, 2.4, "back")
        art.flow(lanes, 30, mid, 1.5, 0.85, 0.05, 0.95, 2.4, "back")
        art.flow(lanes, 14, bright, 1.1, 0.7, 0.15, 0.6, 2.4, "back")
        art.fringe(turn(side[2:8]), lambda x, y: ((x - 200) / 300, 0.8), 70, 8, 1.2, color)


def cap(art, main, brim, button):
    dome = both([(200, 22), (160, 28), (126, 54), (112, 92), (110, 128)]) 
    line = [(290, 128), (262, 116), (230, 110), (200, 108), (170, 110), (138, 116), (110, 128)]
    shape = dome[:5][::-1] + mirror(dome[:4])[:] + [(290, 128)] + line[1:-1]
    art.linear("capfill", [(0, main[0]), (1, main[1])], 0.5, 1)
    art.fill(shape, "url(#capfill)")
    art.clip("cap", shape)
    art.soft([(240, 24), (296, 70), (300, 140), (262, 130), (262, 80)], "#000", 0.28, 8, "cap")
    art.soft([(140, 60), (170, 38), (196, 34), (176, 62), (158, 96), (138, 104)], "#FFF", 0.16, 8, "cap")
    for points in ([(200, 22), (170, 52), (154, 112)], [(200, 22), (230, 52), (246, 112)]):
        art.ink(points, 1.4, "#000", 0.2, 0.2, "cap", 0.35)
    art.oval(200, 23, 6, 3.4, button)
    peak = [(110, 126, 1), (138, 113), (170, 107), (200, 105), (230, 107), (262, 113), (290, 126, 1), (287, 146), (258, 142), (228, 139), (200, 138), (172, 139), (142, 142), (113, 146)]
    art.soft([(118, 140), (200, 134), (282, 140), (278, 164), (200, 154), (122, 164)], art.tone[2], 0.6, 5, "face")
    art.linear("peakfill", [(0, brim[0]), (1, brim[1])])
    art.fill(peak, "url(#peakfill)")
    art.clip("peak", peak)
    art.glaze([(116, 126), (150, 115), (200, 110), (250, 115), (284, 126)], "#FFF", 3, 0.3, 2, "peak")
    art.glaze([(114, 145), (142, 141), (200, 137), (258, 141), (286, 145)], "#000", 3, 0.4, 1, "peak")


def headwear(art):
    wear = art.spec["wear"]
    if not wear:
        return
    if wear == "guard":
        guard(art)
    elif wear == "flat-cap":
        flat_cap(art)
    elif wear == "tie":
        for color, width, opacity in (("#15161A", 5, 1), ("#FFFFFF", 1.2, 0.25)):
            art.ink([(114, 118), (140, 92), (170, 80), (200, 77), (230, 80), (260, 92), (286, 118)], width, color, 0.1, 0.1, None, opacity)
    elif wear == "patka":
        wrap(art, ("#23262E", "#101217"), 34)
    elif wear.startswith("band"):
        color = {"band-white": ("#F6F6F2", "#CDD1D6"), "band-red": ("#C93A35", "#8E1F1E"), "band-blue": ("#2F6FD6", "#1B468F")}[wear]
        shape = [(113, 116), (134, 104), (166, 97), (200, 95), (234, 97), (266, 104), (287, 116), (286, 134), (264, 122), (234, 115), (200, 113), (166, 115), (136, 122), (114, 134)]
        art.linear("bandfill", [(0, color[0]), (1, color[1])], 1, 0)
        art.fill(shape, "url(#bandfill)")
        art.clip("band", shape)
        art.glaze([(118, 120), (160, 104), (200, 101), (240, 104)], "#FFF", 3, 0.3, 2, "band")
    else:
        cap(art, *{
            "cap-maroon": (("#7E1C30", "#4F0E1C"), ("#6B1527", "#430B17"), "#C9A24A"),
            "cap-green": (("#1C5A3C", "#0D3622"), ("#174B32", "#0A2B1B"), "#C9A24A"),
        }[wear])


def wrap(art, colors, height):
    outer = both([(200, height), (156, height + 7), (124, 66), (112, 104), (112, 150)])
    shape = outer[:5][::-1] + mirror(outer[:4]) + [(288, 150), (274, 124), (244, 107), (200, 98), (156, 107), (126, 124)]
    art.linear("wrapfill", [(0, colors[0]), (1, colors[1])], 0.6, 1)
    art.fill(shape, "url(#wrapfill)")
    art.clip("wrap", shape)
    art.glaze(both([(200, 104), (156, 113), (127, 131), (114, 152)]), "#000", 5, 0.4, 2, "wrap")
    for turn in (list, mirror):
        for i in range(5):
            line = turn([(108 + i * 6, 146 - i * 17), (146 + i * 7, 108 - i * 13), (202, 94 - i * 11)])
            art.glaze(line, "#000", 4, 0.45, 2, "wrap")
            art.glaze([(x, y - 4) for x, y in line], "#FFF", 2.4, 0.22, 1, "wrap")
    art.oval(200, height + 1, 19, 15, colors[0])
    art.oval(195, height - 5, 9, 4, "#FFFFFF", 0.22, None, 2)
    art.glaze([(182, height + 11), (200, height + 15), (218, height + 11)], "#000", 3, 0.5, 1, "wrap")


def guard(art):
    outer = both([(200, 34), (158, 40), (126, 62), (110, 98), (106, 140), (110, 176), (120, 186)])
    inner = [(280, 186, 1), (276, 150), (268, 124), (240, 112), (200, 108), (160, 112), (132, 124), (124, 150), (120, 186, 1)]
    shape = outer[:7][::-1] + mirror(outer[:6]) + inner[:-1]
    art.linear("guardfill", [(0, "#3A3D46"), (1, "#15171C")], 0.6, 1)
    art.fill(shape, "url(#guardfill)")
    art.clip("guard", shape)
    art.soft([(140, 70), (170, 50), (196, 46), (176, 72), (150, 98), (134, 104)], "#FFF", 0.2, 5, "guard")
    for turn in (list, mirror):
        art.glaze(turn([(178, 36), (164, 70), (160, 112)]), "#000", 3, 0.6, 1, "guard")
        art.glaze(turn([(112, 128), (136, 104), (160, 98)]), "#000", 3, 0.6, 1, "guard")
        art.glaze(turn([(118, 180), (124, 148), (134, 126), (164, 115), (200, 111)]), "#8A909C", 2, 0.7, 1, "guard")
        for x, y in ((144, 82), (122, 116), (178, 88)):
            art.oval(*turn([(x, y)])[0], 6, 4, "#08090C", 0.85, "guard")


def flat_cap(art):
    dome = [(108, 116), (98, 92), (110, 62), (146, 40), (200, 33), (254, 40), (290, 62), (302, 92), (292, 116), (262, 108), (200, 103), (138, 108)]
    art.linear("flatfill", [(0, "#4A4D55"), (1, "#1E2026")], 0.5, 1)
    art.fill(dome, "url(#flatfill)")
    art.clip("flat", dome)
    art.soft([(130, 76), (164, 54), (210, 50), (180, 72), (140, 92)], "#FFF", 0.16, 8, "flat")
    for turn in (list, mirror):
        art.glaze(turn([(104, 100), (130, 80), (170, 66)]), "#000", 4, 0.4, 3, "flat")
    art.soft([(118, 128), (200, 120), (282, 128), (278, 154), (200, 146), (122, 154)], art.tone[2], 0.6, 5, "face")
    peak = [(110, 112, 1), (150, 102), (200, 99), (250, 102), (290, 112, 1), (284, 130), (244, 126), (200, 124), (156, 126), (116, 130)]
    art.fill(peak, "#1A1C21")
    art.clip("flatpeak", peak)
    art.glaze([(118, 113), (160, 106), (200, 104), (240, 106), (282, 113)], "#FFF", 3, 0.3, 2, "flatpeak")
