from brush import Brush, both, mirror, path
from hair import crown, long_back, headwear
from palette import EYES, HAIR, KIT, SKIN

DEFAULTS = dict(
    skin="wheat", hair="black", eyes="brown", kit="india", style="quiff",
    head=1, cheek=1, jaw=1, chin=0, gap=0, eye=(17.5, 7.2), lid=0, nose=(21, 0), nose_bridge=1,
    brow=dict(), mouth="calm", mouth_width=1, beard=None, beard_color=None, age=0, ear=1,
    freckles=0, glasses=None, zinc=None, wear=None, earring=False, fade=0.6, burn=165,
)


class Portrait(Brush):
    def __init__(self, seed, spec):
        super().__init__(seed)
        unknown = set(spec) - set(DEFAULTS) - {"name", "line", "height", "lean", "part", "lump", "wide", "back", "ragged", "gloss", "knot", "tuft"}
        if unknown:
            raise ValueError(f"{spec.get('name')}: {unknown}")
        self.spec = {**DEFAULTS, **spec}
        self.tone = SKIN[self.spec["skin"]]
        self.shades = HAIR[self.spec["hair"]]
        self.beard_shades = HAIR[self.spec["beard_color"] or self.spec["hair"]]

    def bend(self, x, y):
        s = self.spec
        stops = [(40, s["head"]), (165, s["head"]), (218, s["cheek"]), (275, s["jaw"]), (330, s["jaw"])]
        scale = stops[0][1]
        for (y1, a), (y2, b) in zip(stops, stops[1:]):
            if y >= y1:
                t = min(1, (y - y1) / (y2 - y1))
                t = t * t * (3 - 2 * t)
                scale = a + (b - a) * t
        drop = max(0, y - 225) / 90 * s["chin"]
        return 200 + (x - 200) * scale, y + drop

    def sides(self):
        yield 0, lambda p: list(p)
        yield 1, mirror

    def draw(self):
        self.linear("bg", [(0, "#2C4170"), (1, "#1B2A50")], 1, 1)
        self.add('<rect width="400" height="400" fill="url(#bg)"/>')
        long_back(self)
        self.neck()
        self.shirt()
        self.warp = self.bend
        self.ears()
        self.skin()
        self.temples()
        self.nose()
        self.eyes()
        self.beard()
        self.mouth()
        self.brows()
        self.zinc()
        crown(self)
        headwear(self)
        self.glasses()
        return self.svg()

    def neck(self):
        base, shade, deep = self.tone[:3]
        half = 46 + (self.spec["jaw"] - 1) * 60
        top = 250
        shape = [(200 - half, top, 1), (200 - half, 296), (136, 312, 1), (200, 374, 1), (264, 312, 1), (200 + half, 296), (200 + half, top, 1)]
        self.fill(shape, shade)
        self.clip("neck", shape)
        self.glow(190, 346, (34, 26), base, 0.9, "neck")
        lift = self.spec["chin"]
        self.soft([(194 - half, top), (196 - half, 300 + lift), (172, 326 + lift), (200, 334 + lift), (230, 326 + lift), (204 + half, 300 + lift), (206 + half, top)], deep, 0.95, 5, "neck")

    def shirt(self):
        kit = KIT[self.spec["kit"]]
        shape = [(-10, 430, 1), (0, 372), (34, 346), (92, 328), (141, 303, 1), (168, 341), (200, 366, 1), (232, 341), (259, 303, 1), (308, 328), (366, 346), (400, 372), (410, 430, 1)]
        if kit["neck"] == "crew":
            shape[4:9] = [(141, 303, 1), (162, 327), (200, 341), (238, 327), (259, 303, 1)]
        self.linear("shirt", [(0, kit["shirt"][0]), (1, kit["shirt"][1])], 0.6, 1)
        self.fill(shape, "url(#shirt)")
        self.clip("shirtclip", shape)
        if "sleeve" in kit:
            for side, turn in self.sides():
                self.fill(turn([(-10, 300, 1), (128, 300, 1), (104, 336), (92, 372), (86, 440, 1), (-10, 440, 1)]), kit["sleeve"][side], 1, "shirtclip")
        self.pattern(kit)
        self.soft([(60, 336), (92, 330), (84, 372), (66, 430), (36, 430)], "#000", 0.16, 5, "shirtclip")
        self.soft([(340, 336), (308, 330), (316, 372), (334, 430), (364, 430)], "#000", 0.24, 5, "shirtclip")
        if kit["neck"] == "crew":
            self.soft([(138, 306), (164, 336), (200, 350), (236, 336), (262, 306), (270, 322), (242, 352), (200, 366), (158, 352), (130, 322)], "#000", 0.24, 5, "shirtclip")
        else:
            self.soft([(140, 308), (200, 366), (260, 308), (270, 330), (200, 392), (130, 330)], "#000", 0.28, 5, "shirtclip")
        self.soft([(20, 356), (60, 342), (120, 328), (100, 344), (50, 356), (20, 372)], "#fff", 0.22, 3, "shirtclip")
        if kit["neck"] == "v":
            self.v_neck(kit["trim"])
        elif kit["neck"] == "crew":
            self.crew_neck(kit["trim"])
        else:
            self.polo(kit["collar"], kit["edge"])

    def v_neck(self, trim):
        for _, turn in self.sides():
            inner = 0
            for color in trim:
                outer = inner + 5
                self.fill(turn([
                    (143 - inner * 0.75, 301 + inner * 0.62, 1), (143 - outer * 0.75, 301 + outer * 0.62, 1),
                    (166, 341 + outer), (200, 362 + outer * 1.25, 1), (200, 362 + inner * 1.25, 1), (170, 337 + inner),
                ]), color)
                inner = outer

    def pattern(self, kit):
        if "stripes" in kit:
            for i in range(-4, 5):
                x = 200 + i * 48
                self.fill([(x - 12, 290, 1), (x + 12, 290, 1), (x + 12 + i, 440, 1), (x - 12 + i, 440, 1)], kit["stripes"], 1, "shirtclip")
        if "checks" in kit:
            for row in range(6):
                for column in range(-8, 9):
                    if (row + column) % 2 == 0:
                        x, y = 200 + column * 26, 292 + row * 26
                        self.fill([(x - 13, y, 1), (x + 13, y, 1), (x + 13, y + 26, 1), (x - 13, y + 26, 1)], kit["checks"], 1, "shirtclip")

    def crew_neck(self, trim):
        def curve(depth):
            return [(143 - depth * 0.72, 301 + depth * 0.55), (161 - depth * 0.45, 326 + depth * 0.85), (200, 340 + depth), (239 + depth * 0.45, 326 + depth * 0.85), (257 + depth * 0.72, 301 + depth * 0.55)]

        size = 10 / len(trim)
        for i, color in enumerate(trim):
            inner, outer = curve(i * size), curve((i + 1) * size + 0.4)
            band = [inner[0] + (1,)] + inner[1:-1] + [inner[-1] + (1,), outer[-1] + (1,)] + outer[1:-1][::-1] + [outer[0] + (1,)]
            self.fill(band, color)
        self.ink(curve(10), 1.2, "#000", 0.2, 0.2, None, 0.25)
        self.ink(curve(0), 1.6, "#000", 0.2, 0.2, None, 0.3)

    def polo(self, colors, edge):
        for side, turn in self.sides():
            shape = turn([(147, 290, 1), (130, 303), (120, 322), (150, 352), (172, 372, 1), (200, 366, 1), (168, 338)])
            self.fill(shape, colors[side])
            self.clip(f"collar{side}", shape)
            self.glaze(turn([(120, 322), (150, 352), (172, 372), (200, 366)]), "#000", 5, 0.28, 2, f"collar{side}")
            self.glaze(turn([(125, 320), (150, 344), (173, 364)]), edge, 3, 1, 1, f"collar{side}")

    def ears(self):
        base, shade, deep = self.tone[:3]
        size = self.spec["ear"]
        for side, turn in self.sides():
            shape = [(123, 172), (112, 166), (103, 172), (102, 190), (107, 211), (114, 226), (124, 228)]
            shape = turn([(124 + (x - 124) * size, 198 + (y - 198) * (0.5 + size / 2)) for x, y in shape])
            name = f"ear{side}"
            self.clip(name, shape)
            self.fill(shape, shade)
            self.glaze(shape[:4], base, 9, 0.9, 2, name)
            self.soft(turn([(123, 176), (110, 175), (106, 190), (112, 212), (121, 222)]), deep, 0.42, 3, name)
            self.glaze(turn([(116, 180), (108, 181), (109, 196), (115, 214)]), deep, 2, 0.7, 1, name)
            if self.spec["earring"] and (side == 0 or self.spec["earring"] == "both"):
                self.oval(*turn([(113, 223)])[0], 3.2, 3.2, "#F4F1E6")
                self.oval(*turn([(112, 222)])[0], 1.2, 1.2, "#FFFFFF")

    def skin(self):
        base, shade, deep, light, blush = self.tone[:5]
        face = both([(200, 314), (180, 311), (158, 300), (139, 281), (126, 252), (120, 218), (117, 184), (116, 146), (126, 96), (160, 64), (200, 56)])
        if self.spec["style"] == "shaved":
            face = both([(200, 314), (180, 311), (158, 300), (139, 281), (126, 252), (120, 218), (117, 184), (115, 142), (124, 92), (152, 54), (200, 40)])
        self.clip("face", face)
        self.linear("skin", [(0, base), (0.55, base), (1, shade)])
        self.fill(face, "url(#skin)")
        self.glaze(face, shade, 30, 0.75, 8, "face", True)
        self.glaze(face, deep, 9, 0.5, 3, "face", True)
        self.glow(188, 134, (56, 26), light, 0.9, "face")
        for side, turn in self.sides():
            eye = 163 - self.spec["gap"]
            self.glow(*turn([(eye - 6, 208)])[0], (26, 17), light, 0.5 if side else 0.8, "face")
            self.glow(*turn([(eye - 16, 216)])[0], (28, 22), blush, 0.24, "face")
        self.glow(200, 296, (20, 11), light, 0.35, "face")
        age = self.spec["age"]
        if age:
            for y, reach in ((124, 34), (134, 40), (144, 30))[: 2 + age]:
                self.ink([(200 - reach, y + 1), (180, y - 1), (200, y + 1), (221, y - 1), (200 + reach, y + 1)], 1.3, deep, 0.45, 0.45, "face", 0.34)
            for _, turn in self.sides():
                for a, b in (((143, 180), (132, 174)), ((143, 184), (131, 185)), ((144, 188), (133, 195)))[: 1 + age]:
                    self.ink(turn([a, ((a[0] + b[0]) / 2, (a[1] + b[1]) / 2 + 0.6), b]), 1.3, deep, 0.4, 0.5, "face", 0.65)
        for _ in range(self.spec["freckles"]):
            side = self.random.choice((-1, 1))
            self.oval(200 + side * self.random.uniform(18, 58), self.random.uniform(194, 216), self.random.uniform(0.7, 1.3), self.random.uniform(0.6, 1.1), deep, 0.35, "face")

    def temples(self):
        burn, fade = self.spec["burn"], self.spec["fade"]
        if not fade:
            return
        color = self.shades[0]
        if self.spec["style"] == "shaved":
            for _, turn in self.sides():
                self.soft(turn([(104, 128), (121, 122), (126, 148), (123, burn), (104, burn + 8)]), color, fade * 0.6, 5, "face")
            return
        for _, turn in self.sides():
            self.soft(turn([(108, 106), (136, 108), (133, 134), (128, 152), (110, 162)]), color, min(1, fade + 0.3), 3, "face")
            self.soft(turn([(108, 122), (131, 124), (129, 160), (124, burn), (108, burn + 4)]), color, fade, 3, "face")

    def nose(self):
        base, shade, deep, light = self.tone[:4]
        wide, drop = self.spec["nose"]
        tip = 213 + drop
        self.tip = tip
        self.soft([(186, 174), (189, 192), (184, tip - 16), (176, tip - 4), (184, tip - 2), (192, tip - 14), (192, 184)], shade, 0.75, 2, "face")
        self.soft([(214, 170), (210, 190), (217, tip - 16), (224, tip - 3), (212, tip), (207, tip - 14), (207, 184)], deep, 0.5, 2, "face")
        self.oval(199, (178 + tip) / 2 - 3, 4.5 * self.spec["nose_bridge"], (tip - 178) / 2 - 6, light, 0.8, "face", 2)
        self.oval(198.5, tip - 9, wide * 0.38, 6, light, 0.85, "face", 2)
        self.soft([(200 - wide, tip - 3), (188, tip + 2), (200, tip + 6), (212, tip + 2), (200 + wide, tip - 3), (210, tip + 9), (190, tip + 9)], deep, 0.6, 2, "face")
        for _, turn in self.sides():
            self.ink(turn([(200 - wide * 0.72, tip - 15), (200 - wide * 1.02, tip - 9), (200 - wide, tip - 1), (200 - wide * 0.68, tip + 1)]), 1.9, deep, 0.4, 0.3)
            self.fill(turn([(200 - wide * 0.64, tip + 0.5), (200 - wide * 0.42, tip - 3), (200 - wide * 0.16, tip + 0.5), (200 - wide * 0.36, tip + 2.3)]), "#2A1210")
            smiling = self.spec["mouth"] in ("grin", "beam", "smile")
            fold = [(176, tip - 5), (164, tip + 6), (157, tip + 22)] if smiling else [(178, tip - 4), (169, tip + 5), (163, tip + 16)]
            strength = 0.6 if smiling or self.spec["age"] else 0.35
            self.glaze(turn(fold), deep, 4, strength * 0.7, 2, "face")
            self.ink(turn(fold), 1.6, deep, 0.4, 0.5, None, strength)
        self.ink([(191, tip + 1), (200, tip + 4.5), (209, tip + 1)], 1.8, deep, 0.35, 0.35)

    def eyes(self):
        _, shade, deep = self.tone[:3]
        wide, high = self.spec["eye"]
        center, level = 163 - self.spec["gap"], 178
        lid = self.spec["lid"]
        iris = EYES[self.spec["eyes"]]
        for side, turn in self.sides():
            self.soft(turn([(center + 16, 164), (center + 27, 168), (center + 27, 184), (center + 19, 182)]), deep, 0.5, 3, "face")
            self.soft(turn([(center - 22, 172), (center - 4, 163), (center + 18, 167), (center + 24, 179), (center + 2, 171), (center - 18, 181)]), deep, 0.42, 2, "face")
            self.glaze(turn([(center - 17, 190), (center - 2, 194 + lid), (center + 14, 190)]), deep, 2 + lid * 0.4, 0.42, 1, "face")

            def eye(points):
                return turn([(center + u * wide, level + v * high) + tuple(rest) for u, v, *rest in points])

            droop = lid * 0.09
            shape = eye([(-1, 0.05 + droop, 1), (-0.55, -0.72 + droop), (0.05, -1 + droop), (0.6, -0.68 + droop), (1, 0.35, 1), (0.5, 0.72), (-0.1, 0.85), (-0.6, 0.6)])
            name = f"eye{side}"
            self.clip(name, shape)
            self.fill(shape, "#EFE9E4")
            x = turn([(center + wide * 0.02, 0)])[0][0]
            size = max(high * 1.06, 7)
            self.oval(x, level - 0.3, size, size, "#1C0F0B", 1, name)
            self.oval(x, level, size * 0.82, size * 0.82, iris[0], 1, name)
            self.oval(x, level + size * 0.3, size * 0.55, size * 0.42, iris[1], 0.8, name)
            self.oval(x, level - 0.3, size * 0.42, size * 0.42, "#080505", 1, name)
            self.soft(eye([(-1.1, -1.3), (1.1, -1.3), (1.1, 0.1), (0.5, -0.5 + droop), (0, -0.7 + droop), (-0.5, -0.45 + droop), (-1.1, 0.2)]), "#3A2322", 0.6, 1, name)
            self.oval(x - 2.6, level - 2.6 + lid * 0.4, 1.7, 1.6, "#fff", 1, name)
            self.oval(eye([(0.88, 0.35)])[0][0], level + high * 0.35, 2, 1.6, "#D79A88", 0.8, name)
            self.ink(eye([(-1.12, 0.22 + droop), (-0.55, -0.78 + droop), (0.05, -1.08 + droop), (0.62, -0.75 + droop), (1.02, 0.35)]), 3, "#1A0D0C", 0.3, 0.35)
            self.ink(eye([(-0.9, 0.3), (-0.3, 0.86), (0.3, 0.84), (0.85, 0.55)]), 1.3, deep)
            self.ink(eye([(-1.0, -0.75 + droop * 0.6), (-0.4, -1.6 + droop), (0.25, -1.75 + droop), (0.85, -1.1)]), 1.6 + lid * 0.25, deep)

    def brows(self):
        look = {"thick": 1, "arch": 1, "rise": 0, "tilt": 0, "long": 1, **self.spec["brow"]}
        color = look.get("color", self.shades[0] if self.spec["hair"] not in ("grey", "salt", "blond") else HAIR["lightbrown" if self.spec["hair"] == "blond" else "darkbrown"][0])
        center = 163 - self.spec["gap"]
        thick, arch = look["thick"], look["arch"]
        upper = [(-28, -10, 1), (-20, -14 - 5 * arch), (-6, -17 - 7 * arch), (8, -18 - 5.5 * arch), (22, -19)]
        lower = [(26, -14), (23, -10), (8, -18 - 5.5 * arch + 8.5 * thick), (-8, -17 - 7 * arch + 7 * thick), (-20, -14 - 5 * arch + 5 * thick)]
        for side, turn in self.sides():
            lift = look.get("cock", 0) if side else 0

            def shape(points):
                return turn([(center + x * look["long"], 178 + y - look["rise"] - lift + look["tilt"] * x / 25) + tuple(r) for x, y, *r in points])

            whole = shape(upper + lower)
            self.fill(whole, color, look.get("solid", 1))
            way = -1 if side else 1
            self.fringe(shape(upper), lambda x, y: (-0.75 * way, -0.45), 34, 2.6, 0.8, color, None, look.get("solid", 1))

    def beard_zone(self, low, full=True):
        shift = self.tip - 213
        cheek = [(112, low, 1), (124, low + 18), (136, 241), (150, 253)]
        edge = [(157, 252 + shift, 1), (160, 236 + shift), (170, 226 + shift), (184, 219 + shift), (194, 217 + shift), (200, 220 + shift), (206, 217 + shift), (216, 219 + shift), (230, 226 + shift), (240, 236 + shift), (243, 252 + shift, 1)]
        rim = [(284, 262), (262, 302), (232, 319), (200, 324), (168, 319), (138, 302), (116, 262)]
        return cheek, edge, cheek + edge + mirror(cheek)[::-1] + rim

    def beard(self):
        kind = self.spec["beard"]
        shift = self.tip - 213
        self.mouth_level = 243 + shift
        if not kind:
            return
        color, dark, mid, bright = self.beard_shades
        cheek, edge, whole = self.beard_zone(204)
        if kind in ("shadow", "stubble", "scruff"):
            strength, amount = {"shadow": (0.2, 0), "stubble": (0.34, 620), "scruff": (0.55, 1100)}[kind]
            self.soft(whole, color, strength, 5, "face")
            self.dots(whole, color, amount)
            self.glow(200, self.mouth_level + 7, (36, 16), self.tone[0], 0.6, "face")
            return
        if kind in ("moustache", "handlebar", "goatee", "circle"):
            self.soft(whole, color, 0.13, 5, "face")
        if kind in ("moustache", "handlebar", "goatee", "circle"):
            self.moustache(kind, color, dark, mid, shift)
        if kind in ("goatee", "circle"):
            self.goatee(kind, color, dark, mid, shift)
        if kind in ("full", "long", "short", "chinstrap"):
            self.full_beard(kind, cheek, edge, whole, color, dark, mid, bright)

    def dots(self, area, color, amount):
        outline = [p[:2] for p in area]

        def inside(x, y):
            hit = False
            for (x1, y1), (x2, y2) in zip(outline, outline[-1:] + outline[:-1]):
                if (y1 > y) != (y2 > y) and x < (x2 - x1) * (y - y1) / (y2 - y1) + x1:
                    hit = not hit
            return hit

        lines = []
        while len(lines) < amount:
            x, y = self.random.uniform(110, 290), self.random.uniform(190, 326)
            if inside(x, y):
                lean = (x - 200) * 0.006 + self.random.uniform(-0.5, 0.5)
                lines.append([(x, y), (x + lean, y + 1.2), (x + lean * 2, y + 2.4)])
        if lines:
            self.strands(lines, color, 0.75, "face", 0.55)

    def moustache(self, kind, color, dark, mid, shift):
        end = {"moustache": (160, 246), "handlebar": (152, 278), "goatee": (158, 250), "circle": (156, 256)}[kind]
        if kind == "moustache" and self.spec["mouth"] in ("grin", "beam"):
            end = (160, 239)
        if kind == "goatee" and self.spec["mouth"] in ("grin", "beam"):
            end = (157, 242)
        side = [(200, 221 + shift), (194, 218 + shift), (182, 221 + shift), (168, 229 + shift), (158, 240 + shift), (end[0] - 3, end[1] + shift), (end[0] + 6, end[1] + 1 + shift), (171, 241 + shift), (186, 237 + shift), (200, 237 + shift)]
        shape = side + mirror(side)[::-1][1:-1]
        self.fill(shape, color, 1, "face")
        self.fringe(side[:6], lambda x, y: (-0.6, 0.65), 80, 4, 0.9, color)
        self.fringe(mirror(side[:6]), lambda x, y: (0.6, 0.65), 80, 4, 0.9, color)
        for _, turn in self.sides():
            guides = [turn([(198, 222 + shift), (186, 224 + shift), (170, 232 + shift), (end[0], end[1] - 6 + shift)]), turn([(198, 234 + shift), (188, 234 + shift), (174, 238 + shift), (end[0] + 4, end[1] - 1 + shift)])]
            self.flow(guides, 26, dark, 1.2, 0.8, 0, 1, 1, "face")
            self.flow(guides, 14, mid, 0.9, 0.75, 0.05, 0.9, 1, "face")

    def goatee(self, kind, color, dark, mid, shift):
        if kind == "circle":
            side = [(154, 250 + shift), (158, 272), (170, 296), (186, 311), (200, 315), (200, 268 + shift), (184, 266 + shift), (170, 258 + shift), (164, 248 + shift)]
        else:
            side = [(178, 270 + shift), (176, 288), (184, 308), (200, 315), (200, 264 + shift), (190, 266 + shift)]
        for _, turn in self.sides():
            self.fill(turn(side), color, 1, "face")
        ring = side[:4] + mirror(side[:4])[::-1]
        self.fringe(ring, lambda x, y: ((x - 200) / 90, 0.6), 90, 4, 0.9, color, "face")
        self.fill([(186, 266 + shift), (214, 266 + shift), (212, 312), (188, 312)], color, 1, "face")
        guides = [[(176, 270 + shift), (178, 290), (188, 310)], [(190, 268 + shift), (192, 290), (196, 314)], [(210, 268 + shift), (208, 290), (204, 314)], [(224, 270 + shift), (222, 290), (212, 310)]]
        self.flow(guides, 40, dark + mid, 1.1, 0.7, 0, 1, 1.5, "face")

    def full_beard(self, kind, cheek, edge, whole, color, dark, mid, bright):
        solid = 0.86 if kind == "short" else 1
        bottom = {"short": 0, "full": 4, "long": 30, "chinstrap": 0}[kind]
        if bottom:
            skirt = [(150, 284, 1), (151, 298 + bottom * 0.2), (164, 310 + bottom * 0.7), (181, 321 + bottom), (200, 325 + bottom), (219, 321 + bottom), (236, 310 + bottom * 0.7), (249, 298 + bottom * 0.2), (250, 284, 1), (200, 270)]
            self.fill(skirt, color)
            self.fringe(skirt[1:8], lambda x, y: ((x - 200) / 160, 0.8), 120, 5, 1, color)
        for _, turn in self.sides():
            self.soft(turn([(112, 180), (127, 190), (136, 232), (150, 246), (150, 300), (120, 290)]), color, 0.72, 5, "face")
        if kind == "chinstrap":
            whole = both([(200, 284), (178, 282), (160, 270), (146, 250), (130, 216), (112, 196), (116, 262), (138, 302), (168, 319), (200, 324)])
            self.fill(whole, color, 1, "face")
        else:
            self.fill(whole, color, solid, "face")
        for side, turn in self.sides():
            way = -1 if side else 1
            self.fringe(turn(cheek), lambda x, y: (0.25 * way, 0.95), 120, 6, 0.95, color, "face")
            self.fringe(turn([(118, 206), (132, 226), (148, 243)]), lambda x, y: (0.2 * way, 0.95), 70, 5, 0.8, color, "face", 0.55)
        if kind != "chinstrap":
            self.fringe(edge, lambda x, y: (-0.7 if x < 200 else 0.7, 0.6), 110, 3.6, 0.85, color, "face")
        reach = bottom
        guides = [[(118, 214), (122, 250), (152, 296 + reach * 0.3)], [(140, 250), (150, 280), (170, 310 + reach * 0.8)], [(170, 264), (176, 290), (188, 318 + reach)], [(200, 264), (200, 290), (200, 320 + reach)], [(230, 264), (224, 290), (212, 318 + reach)], [(260, 250), (250, 280), (230, 310 + reach * 0.8)], [(282, 214), (278, 250), (248, 296 + reach * 0.3)]]
        self.flow(guides, 100, dark, 1.3, 0.75, 0, 1, 2, None)
        self.flow(guides, 44, mid, 1, 0.6, 0.12, 0.85, 2, None)
        if self.spec["hair"] in ("salt", "grey") or self.spec["beard_color"] in ("salt", "grey"):
            self.flow(guides[1:-1], 30, bright, 0.9, 0.6, 0.1, 0.9, 2, None)

    def mouth(self):
        base, shade, deep, light, blush, upper, lower, gloss = self.tone
        kind = self.spec["mouth"]
        level = self.mouth_level - 243
        wide = self.spec["mouth_width"]
        hairy = self.spec["beard"] in ("full", "long", "short", "goatee", "circle")

        def put(points, skew=0):
            return [(200 + (p[0] - 200) * wide, p[1] + level + skew * (p[0] - 200) / 34) + tuple(p[2:]) for p in points]

        if kind in ("grin", "beam"):
            deep_drop = 4 if kind == "beam" else 0
            if not hairy:
                self.soft(put([(180, 266), (200, 270), (220, 266), (212, 276), (188, 276)]), deep, 0.45, 2, "face")
            inner = put([(166, 238.5, 1), (181, 242.5), (192, 243), (200, 243.8), (208, 243), (219, 242.5), (234, 238.5, 1), (227, 250 + deep_drop), (214, 257.5 + deep_drop), (200, 259.3 + deep_drop), (186, 257.5 + deep_drop), (173, 250 + deep_drop)])
            outer = put([(160, 235.5, 1), (176, 237.4), (190, 236.6), (195, 236.8), (200, 238.4), (205, 236.8), (210, 236.6), (224, 237.4), (240, 235.5, 1), (232, 252 + deep_drop), (217, 264 + deep_drop), (200, 267 + deep_drop), (183, 264 + deep_drop), (168, 252 + deep_drop)])
            under = put([(160, 235.5, 1), (173, 249 + deep_drop), (186, 256.8 + deep_drop), (200, 258.6 + deep_drop), (214, 256.8 + deep_drop), (227, 249 + deep_drop), (240, 235.5, 1), (232, 252 + deep_drop), (217, 264 + deep_drop), (200, 267 + deep_drop), (183, 264 + deep_drop), (168, 252 + deep_drop)])
            self.lips(outer, under, upper, lower, gloss, 263 + level + deep_drop)
            self.teeth(inner, 243 + level, 35 * wide, 13 + deep_drop * 0.5)
            self.ink(put([(157, 234), (164, 238), (178, 242), (192, 242.8), (200, 243.8), (208, 242.8), (222, 242), (236, 238), (243, 234)]), 1.7, "#4A1F19", 0.3, 0.3)
            if not hairy:
                for way in (-1, 1):
                    self.soft([(200 + way * 43 * wide, 230 + level), (200 + way * 48 * wide, 236 + level), (200 + way * 46 * wide, 245 + level), (200 + way * 42 * wide, 240 + level)], deep, 0.45, 2, "face")
        else:
            curve, skew = {"calm": (1, -0.5), "smile": (3.4, 0), "smirk": (1.8, -2.4), "firm": (-0.8, 0)}[kind]
            if hairy:
                hole = put([(167, 238), (180, 234), (192, 232), (200, 234), (208, 232), (220, 234), (233, 238), (232, 251), (221, 258), (209, 254), (200, 257), (191, 254), (179, 258), (168, 251)])
                self.fill(hole, shade)
                self.clip("chin", hole)
                self.glow(200, 250 + level, (34, 12), base, 0.9, "chin")
                self.fringe(hole[7:], lambda x, y: (0, -0.9), 60, 2.4, 0.8, self.beard_shades[0])
            rise = lambda x: -curve * ((x - 200) / 32) ** 2 + curve * 0.3
            shaped = lambda points: put([(p[0], p[1] + rise(p[0])) + tuple(p[2:]) for p in points], skew)
            top = shaped([(168, 241, 1), (182, 237.5), (192, 234.8), (196, 234.8), (200, 236.2), (204, 234.8), (208, 234.8), (218, 237.5), (232, 241, 1), (218, 242), (208, 243), (200, 243.6), (192, 243), (182, 242)])
            low = shaped([(170, 241.4, 1), (182, 242), (192, 243), (200, 243.6), (208, 243), (218, 242), (230, 241.4, 1), (221, 248.5), (211, 252), (200, 253), (189, 252), (179, 248.5)])
            self.lips(top, low, upper, lower, gloss, 248.4 + level + curve * 0.3)
            self.ink(shaped([(163, 240), (170, 241.4), (182, 242.2), (192, 243), (200, 243.8), (208, 243), (218, 242.2), (230, 241.4), (237, 240)]), 1.9, "#54261E", 0.3, 0.3)
            if not hairy:
                self.soft(put([(184, 255.5), (200, 258), (216, 255.5), (209, 262), (191, 262)]), deep, 0.38, 2, "face")
                if kind != "firm":
                    for way in (-1, 1):
                        self.soft(put([(200 + way * 36, 237 - curve), (200 + way * 40, 240 - curve), (200 + way * 38, 245 - curve)]), deep, 0.4, 1, "face")
        if not hairy:
            self.ink([(189, 287 + level * 0.5), (200, 289.5 + level * 0.5), (211, 287 + level * 0.5)], 1.6, deep, 0.45, 0.45, None, 0.4)

    def lips(self, top, low, upper, lower, gloss, shine):
        self.fill(top, upper)
        self.fill(low, lower)
        self.clip("lowlip", low)
        self.clip("toplip", top)
        self.glaze(low, "#6A2E26", 3, 0.42, 2, "lowlip", True)
        self.oval(198, shine, 13 * self.spec["mouth_width"], 2.5, gloss, 0.7, "lowlip", 2)
        self.glaze(top[1: len(top) // 2], gloss, 1.6, 0.35, 1, "toplip")
        self.strands([[(200 + d, shine - 2.5), (200 + d * 1.05, shine), (200 + d * 1.08, shine + 2.5)] for d in range(-13, 14, 5)], "#7A3A30", 0.6, "lowlip", 0.35)

    def teeth(self, mouth, level, span, drop):
        self.clip("mouth", mouth)
        self.fill(mouth, "#3A1013")
        self.oval(200, level + drop + 7, span * 0.5, 6, "#A34B48", 1, "mouth", 2)
        self.linear("tooth", [(0, "#E9E2DA"), (0.35, "#FFFEFB"), (1, "#F3EEE8")])
        across = 0
        scale = span / 35
        for width, size in ((9.6, 1), (7.7, 0.9), (7.6, 0.95), (6.4, 0.84), (5.6, 0.74), (4.6, 0.62)):
            width *= scale
            for way in (-1, 1):
                x = 200 + way * (across + width / 2)
                bow = ((x - 200) / span) ** 2
                top, bottom = level - 5 - bow * 7, level - bow * 9 + drop * size
                half = width / 2
                self.fill([(x - half, top, 1), (x + half, top, 1), (x + half * 0.98, bottom - 3.2), (x + half * 0.6, bottom - 0.3), (x, bottom + 0.3), (x - half * 0.6, bottom - 0.3), (x - half * 0.98, bottom - 3.2)], "url(#tooth)", 1, "mouth")
                self.ink([(x + half, top), (x + half, (top + bottom) / 2), (x + half * 0.98, bottom - 2)], 0.8, "#BDB0A6", 0.1, 0.3, "mouth", 0.8)
            across += width
        self.soft([(200 - span - 6, level - 20), (200 + span + 6, level - 20), (200 + span + 2, level - 6), (200 + span * 0.6, level - 2.2), (200, level + 1.6), (200 - span * 0.6, level - 2.2), (200 - span - 2, level - 6)], "#4A2420", 0.5, 1, "mouth")
        for way in (-1, 1):
            self.soft([(200 + way * (span + 4), level - 14), (200 + way * span * 0.74, level - 6), (200 + way * span * 0.7, level + 14), (200 + way * (span + 4), level + 14)], "#3A1512", 0.6, 3, "mouth")

    def zinc(self):
        if self.spec["zinc"] == "lips":
            self.soft(both([(200, 236), (184, 235), (168, 241), (178, 251), (200, 256)]), "#F7F5EE", 0.92, 1, "face")
            self.ink([(166, 242), (184, 243.5), (200, 244.6), (216, 243.5), (234, 242)], 1.7, "#8B7F76")

    def glasses(self):
        kind = self.spec["glasses"]
        if not kind:
            return
        center = 163 - self.spec["gap"]
        for _, turn in self.sides():
            lens = turn([(center - 27, 165), (center, 161), (center + 24, 165), (center + 25, 182), (center + 16, 198), (center - 6, 201), (center - 24, 195), (center - 29, 180)])
            self.fill(lens, "#DCE8F2", 0.16)
            self.within(None, f'<path fill="none" stroke="#22252B" stroke-width="{3.4 if kind == "bold" else 2.2}" d="{path(self.place(lens))}"/>')
            self.ink(turn([(center - 28, 174), (center - 38, 172), (center - 46, 174)]), 3.4, "#22252B", 0.1, 0.1)
            self.ink(turn([(center - 18, 170), (center - 21, 178), (center - 20, 186)]), 2.4, "#FFFFFF", 0.4, 0.4, None, 0.5)
        self.ink([(center + 24, 174), (200, 169), (400 - center - 24, 174)], 3.2, "#22252B", 0.1, 0.1)
