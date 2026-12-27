import math
import random


def number(value):
    text = f"{value:.1f}"
    return text[:-2] if text.endswith(".0") else text


def spline(points, closed):
    total = len(points)
    pieces = []
    for i in range(total if closed else total - 1):
        def at(k):
            return points[k % total] if closed else points[max(0, min(total - 1, k))]
        a, b, c, d = at(i - 1), at(i), at(i + 1), at(i + 2)
        first = (b[0] + (c[0] - a[0]) / 6, b[1] + (c[1] - a[1]) / 6)
        second = (c[0] - (d[0] - b[0]) / 6, c[1] - (d[1] - b[1]) / 6)
        pieces.append((b, first, second, c))
    return pieces


def smooth_path(points, closed=True):
    text = f"M{number(points[0][0])} {number(points[0][1])}"
    for _, a, b, c in spline(points, closed):
        text += "C" + " ".join(number(v) for p in (a, b, c) for v in p[:2])
    return text + ("Z" if closed else "")


def path(points, closed=True):
    if not any(len(p) == 3 for p in points):
        return smooth_path(points, closed)
    points = list(points)
    if closed:
        start = next(i for i, p in enumerate(points) if len(p) == 3)
        points = points[start:] + points[: start + 1]
    runs = [[points[0]]]
    for i, p in enumerate(points[1:], 1):
        runs[-1].append(p)
        if len(p) == 3 and i < len(points) - 1:
            runs.append([p])
    text = ""
    for run in runs:
        piece = smooth_path([p[:2] for p in run], False)
        text += piece if not text else piece[piece.index("C"):]
    return text + ("Z" if closed else "")


def sample(points, steps=6):
    result = []
    for a, b, c, d in spline([p[:2] for p in points], False):
        for j in range(steps):
            t = j / steps
            u = 1 - t
            result.append(tuple(
                u**3 * a[i] + 3 * u * u * t * b[i] + 3 * u * t * t * c[i] + t**3 * d[i] for i in (0, 1)
            ))
    return result + [points[-1][:2]]


def taper(width, start, end, low=0.12):
    def at(t):
        scale = 1
        if start and t < start:
            scale = min(scale, low + (1 - low) * math.sin(t / start * math.pi / 2))
        if end and t > 1 - end:
            scale = min(scale, low + (1 - low) * math.sin((1 - t) / end * math.pi / 2))
        return width * scale
    return at


def ribbon(points, width_at):
    line = sample(points, 4)
    last = len(line) - 1
    left, right = [], []
    for i, (x, y) in enumerate(line):
        a, b = line[max(0, i - 1)], line[min(last, i + 1)]
        dx, dy = b[0] - a[0], b[1] - a[1]
        length = math.hypot(dx, dy) or 1
        half = width_at(i / last) / 2
        left.append((x - dy / length * half, y + dx / length * half))
        right.append((x + dy / length * half, y - dx / length * half))
    return smooth_path(left[::2] + [left[-1]] + right[::-1][::2])


def mirror(points):
    return [(400 - p[0],) + tuple(p[1:]) for p in points]


def both(points):
    other = mirror(points)[::-1]
    if points[-1][0] == 200:
        other = other[1:]
    if points[0][0] == 200:
        other = other[:-1]
    return points + other


class Brush:
    def __init__(self, seed):
        self.out = []
        self.defs = []
        self.random = random.Random(seed)
        self.warp = None
        self.count = 0
        for blur in (1, 2, 3, 5, 8, 12):
            self.defs.append(
                f'<filter id="b{blur}" x="-80%" y="-80%" width="260%" height="260%">'
                f'<feGaussianBlur stdDeviation="{blur}"/></filter>'
            )

    def place(self, points):
        if not self.warp:
            return list(points)
        return [self.warp(p[0], p[1]) + tuple(p[2:]) for p in points]

    def add(self, text):
        self.out.append(text)

    def clip(self, name, points):
        self.defs.append(f'<clipPath id="{name}"><path d="{path(self.place(points))}"/></clipPath>')

    def linear(self, name, stops, x2=0, y2=1):
        body = "".join(f'<stop offset="{at}" stop-color="{color}"/>' for at, color in stops)
        self.defs.append(f'<linearGradient id="{name}" x1="0" y1="0" x2="{x2}" y2="{y2}">{body}</linearGradient>')

    def within(self, clip, text):
        self.add(f'<g clip-path="url(#{clip})">{text}</g>' if clip else text)

    def fill(self, points, color, opacity=1, clip=None):
        self.within(clip, f'<path fill="{color}" opacity="{opacity}" d="{path(self.place(points))}"/>')

    def soft(self, points, color, opacity, blur, clip=None):
        shape = path(self.place(points))
        self.within(clip, f'<path fill="{color}" opacity="{opacity}" filter="url(#b{blur})" d="{shape}"/>')

    def glaze(self, points, color, width, opacity, blur, clip, closed=False):
        self.within(clip, (
            f'<path fill="none" stroke="{color}" stroke-width="{width}" stroke-linecap="round" '
            f'stroke-linejoin="round" opacity="{opacity}" filter="url(#b{blur})" '
            f'd="{path(self.place(points), closed)}"/>'
        ))

    def glow(self, x, y, size, color, opacity, clip):
        self.count += 1
        name = f"g{self.count}"
        x, y = self.place([(x, y)])[0]
        self.defs.append(
            f'<radialGradient id="{name}"><stop offset="0" stop-color="{color}" stop-opacity="{opacity}"/>'
            f'<stop offset="1" stop-color="{color}" stop-opacity="0"/></radialGradient>'
        )
        self.within(clip, f'<ellipse cx="{x}" cy="{y}" rx="{size[0]}" ry="{size[1]}" fill="url(#{name})"/>')

    def oval(self, x, y, rx, ry, color, opacity=1, clip=None, blur=None):
        x, y = self.place([(x, y)])[0]
        extra = f' filter="url(#b{blur})"' if blur else ""
        self.within(clip, (
            f'<ellipse cx="{number(x)}" cy="{number(y)}" rx="{rx:.2f}" ry="{ry:.2f}" '
            f'fill="{color}" opacity="{opacity}"{extra}/>'
        ))

    def ink(self, points, width, color, start=0.4, end=0.4, clip=None, opacity=1):
        shape = ribbon(self.place([p[:2] for p in points]), taper(width, start, end))
        self.within(clip, f'<path fill="{color}" opacity="{opacity}" d="{shape}"/>')

    def strands(self, lines, color, width, clip=None, opacity=1):
        shape = "".join(ribbon(self.place(line), taper(width, 0.35, 0.5, 0.1)) for line in lines)
        self.within(clip, f'<path fill="{color}" opacity="{opacity}" d="{shape}"/>')

    def fringe(self, line, direction, amount, length, width, color, clip=None, opacity=1):
        spots = sample(line, 12)
        lines = []
        for _ in range(amount):
            x, y = spots[self.random.randrange(len(spots))]
            x += self.random.uniform(-1, 1)
            y += self.random.uniform(-1, 1)
            dx, dy = direction(x, y)
            reach = length * self.random.uniform(0.5, 1.2)
            drift = self.random.uniform(-0.25, 0.25)
            lines.append([
                (x - dx * reach * 0.5, y - dy * reach * 0.5),
                (x + dx * reach * 0.3 + drift, y + dy * reach * 0.3),
                (x + (dx + drift) * reach, y + dy * reach),
            ])
        self.strands(lines, color, width, clip, opacity)

    def flow(self, guides, amount, colors, width, opacity, start=0, end=1, jitter=1.6, clip="hair"):
        guides = [sample(g) for g in guides]
        size = min(map(len, guides))
        lines = {color: [] for color in colors}
        for i in range(amount):
            u = (i + self.random.random()) / amount * (len(guides) - 1)
            lane = min(int(u), len(guides) - 2)
            mix = u - lane
            a, b = self.random.uniform(-jitter, jitter), self.random.uniform(-jitter, jitter)
            first = max(0, start + self.random.uniform(-0.06, 0.06))
            final = min(1, end + self.random.uniform(-0.1, 0.06))
            line = []
            for step in range(6):
                t = (first + (final - first) * step / 5) * (size - 1)
                k = min(int(t), size - 2)
                part = t - k
                near, far = (
                    [guides[lane + o][k][c] * (1 - part) + guides[lane + o][k + 1][c] * part for c in (0, 1)]
                    for o in (0, 1)
                )
                line.append((
                    near[0] * (1 - mix) + far[0] * mix + a + (b - a) * step / 5,
                    near[1] * (1 - mix) + far[1] * mix + b + (a - b) * 0.4 * step / 5,
                ))
            lines[self.random.choice(colors)].append(line)
        for color, group in lines.items():
            if group:
                self.strands(group, color, width, clip, opacity)

    def svg(self):
        return (
            '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 400 400"><defs>'
            + "".join(self.defs) + "</defs>" + "".join(self.out) + "</svg>"
        )
