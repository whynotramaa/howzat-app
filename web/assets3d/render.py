"""Howzat 3D asset kit.
Stills:  python render.py OUT_DIR SIZE SAMPLES [name ...]
Motion:  python render.py OUT_DIR SIZE SAMPLES --anim [name ...]
"""
import bpy, bmesh, math, sys, os, random
import numpy as np
from mathutils import Vector, Matrix

OUT, SIZE, SAMPLES = sys.argv[1], int(sys.argv[2]), int(sys.argv[3])
ONLY = sys.argv[4:]
H = {}
AMBER, AMBER2, INK, BONE = "#FFBE1A", "#FF8A00", "#16171A", "#F2EEE6"

def lin(h, a=1.0):
    v = [int(h[i:i + 2], 16) / 255 for i in (1, 3, 5)]
    return tuple((x / 12.92 if x <= .04045 else ((x + .055) / 1.055) ** 2.4) for x in v) + (a,)

def mat(name, color, rough=.45, metal=0., coat=0., sss=0., emit=0., bump=None, sheen=0.):
    m = bpy.data.materials.new(name); m.use_nodes = True
    nt = m.node_tree; b = nt.nodes["Principled BSDF"]
    b.inputs["Base Color"].default_value = lin(color)
    b.inputs["Roughness"].default_value = rough
    b.inputs["Metallic"].default_value = metal
    b.inputs["Coat Weight"].default_value = coat
    b.inputs["Coat Roughness"].default_value = .12
    b.inputs["Sheen Weight"].default_value = sheen
    if sss:
        b.inputs["Subsurface Weight"].default_value = sss
        b.inputs["Subsurface Radius"].default_value = (.12, .06, .03)
    if emit:
        b.inputs["Emission Color"].default_value = lin(color)
        b.inputs["Emission Strength"].default_value = emit
    if bump:
        kind, scale, strength = bump
        t = nt.nodes.new("ShaderNodeTexVoronoi" if kind == "cell" else "ShaderNodeTexNoise")
        t.inputs["Scale"].default_value = scale
        c = nt.nodes.new("ShaderNodeTexCoord"); nt.links.new(c.outputs["Object"], t.inputs["Vector"])
        bp = nt.nodes.new("ShaderNodeBump"); bp.inputs["Strength"].default_value = strength; bp.inputs["Distance"].default_value = .02
        nt.links.new(t.outputs[0], bp.inputs["Height"]); nt.links.new(bp.outputs[0], b.inputs["Normal"])
    return m

def link(me, name, m=None, smooth=True):
    o = bpy.data.objects.new(name, me); bpy.context.scene.collection.objects.link(o)
    if m: me.materials.append(m)
    if smooth:
        for p in me.polygons: p.use_smooth = True
    return o

def from_bm(bm, name, m, smooth=True):
    me = bpy.data.meshes.new(name); bm.to_mesh(me); bm.free(); return link(me, name, m, smooth)

def bevel(o, w=.04, s=5, angle=40):
    b = o.modifiers.new("b", "BEVEL"); b.width = w; b.segments = s; b.limit_method = "ANGLE"; b.angle_limit = math.radians(angle); b.harden_normals = False
    n = o.modifiers.new("n", "WEIGHTED_NORMAL"); n.keep_sharp = True
    return o

def cyl(r, h, m, loc=(0, 0, 0), rot=(0, 0, 0), r2=None, bev=.03, seg=96):
    bm = bmesh.new(); bmesh.ops.create_cone(bm, cap_ends=True, segments=seg, radius1=r, radius2=r if r2 is None else r2, depth=h)
    o = from_bm(bm, "cyl", m); o.location = loc; o.rotation_euler = rot
    return bevel(o, bev) if bev else o

def box(sx, sy, sz, m, loc=(0, 0, 0), rot=(0, 0, 0), bev=.06):
    bm = bmesh.new(); bmesh.ops.create_cube(bm, size=1)
    bmesh.ops.scale(bm, vec=(sx, sy, sz), verts=bm.verts)
    o = from_bm(bm, "box", m); o.location = loc; o.rotation_euler = rot
    return bevel(o, bev, 6) if bev else o

def ball(r, m, loc=(0, 0, 0), sub=5):
    bm = bmesh.new(); bmesh.ops.create_icosphere(bm, subdivisions=sub, radius=r)
    o = from_bm(bm, "ball", m); o.location = loc; return o

def torus(R, r, m, loc=(0, 0, 0), rot=(0, 0, 0), arc=2 * math.pi, start=0, n=96, k=24):
    bm = bmesh.new(); rings = []; closed = arc > 6.28
    cnt = n if closed else n + 1
    for i in range(cnt):
        a = start + arc * i / n; c = Vector((math.cos(a) * R, math.sin(a) * R, 0)); d = c.normalized()
        rings.append([bm.verts.new(c + d * (math.cos(t) * r) + Vector((0, 0, math.sin(t) * r))) for t in [2 * math.pi * j / k for j in range(k)]])
    for i in range(cnt if closed else cnt - 1):
        A, B = rings[i], rings[(i + 1) % cnt]
        for j in range(k): bm.faces.new((A[j], B[j], B[(j + 1) % k], A[(j + 1) % k]))
    o = from_bm(bm, "torus", m); o.location = loc; o.rotation_euler = rot; return o

def lathe(profile, m, n=128, sub=2):
    bm = bmesh.new(); vs = [bm.verts.new((r, 0, z)) for r, z in profile]
    es = [bm.edges.new((vs[i], vs[i + 1])) for i in range(len(vs) - 1)]
    bmesh.ops.spin(bm, geom=vs + es, cent=(0, 0, 0), axis=(0, 0, 1), angle=2 * math.pi, steps=n, use_merge=True)
    bmesh.ops.remove_doubles(bm, verts=bm.verts, dist=1e-4); bmesh.ops.recalc_face_normals(bm, faces=bm.faces)
    o = from_bm(bm, "lathe", m)
    s = o.modifiers.new("s", "SUBSURF"); s.levels = s.render_levels = sub; return o

def prism(pts, h, m, loc=(0, 0, 0), rot=(0, 0, 0), bev=.05, seg=6):
    bm = bmesh.new(); f = bm.faces.new([bm.verts.new((x, y, -h / 2)) for x, y in pts])
    e = bmesh.ops.extrude_face_region(bm, geom=[f]); bmesh.ops.translate(bm, vec=(0, 0, h), verts=[v for v in e["geom"] if isinstance(v, bmesh.types.BMVert)])
    bmesh.ops.recalc_face_normals(bm, faces=bm.faces)
    o = from_bm(bm, "prism", m); o.location = loc; o.rotation_euler = rot
    return bevel(o, bev, seg, 25) if bev else o

def poly(n, r, rot=0): return [(r * math.cos(rot + 2 * math.pi * i / n), r * math.sin(rot + 2 * math.pi * i / n)) for i in range(n)]
def star(R, r, rot=math.pi / 2): return [((R if i % 2 == 0 else r) * math.cos(rot + math.pi * i / 5), (R if i % 2 == 0 else r) * math.sin(rot + math.pi * i / 5)) for i in range(10)]

def group(objs, rot=(0, 0, 0), loc=(0, 0, 0), scale=1):
    e = bpy.data.objects.new("g", None); bpy.context.scene.collection.objects.link(e)
    for o in objs:
        if o.parent is None: o.parent = e
    e.rotation_euler = [math.radians(a) for a in rot]; e.location = loc; e.scale = (scale,) * 3; H["root"] = e; return e

def panels(polys, mats, groove=.05, width=.055, levels=5):
    """Sphere built from flat polygons pushed out to radius 1, with a soft groove along every edge."""
    objs = []
    for pts, mi in polys:
        c = sum(pts, Vector()) / len(pts); bm = bmesh.new()
        cv = bm.verts.new(c); vs = [bm.verts.new(p) for p in pts]
        for i in range(len(vs)): bm.faces.new((cv, vs[i], vs[(i + 1) % len(vs)]))
        bmesh.ops.subdivide_edges(bm, edges=bm.edges, cuts=2 ** levels - 1, use_grid_fill=True)
        for v in bm.verts:
            d = min((v.co - pts[i]).cross(pts[(i + 1) % len(pts)] - pts[i]).length / (pts[(i + 1) % len(pts)] - pts[i]).length for i in range(len(pts)))
            v.co = v.co.normalized() * (1 - groove * math.exp(-(d / width) ** 2))
        bmesh.ops.recalc_face_normals(bm, faces=bm.faces)
        if sum((f.normal.dot(f.calc_center_median()) for f in bm.faces)) < 0: bmesh.ops.reverse_faces(bm, faces=bm.faces)
        objs.append(from_bm(bm, "panel", mats[mi]))
    return objs

GOLD = lambda: mat("gold", "#FFCB5C", .24, .92)
TURF = lambda: mat("turf", "#2F8F4E", .9, sheen=.4, bump=("n", 60, .5))
DARK = lambda: mat("dark", "#24262B", .38, coat=.3)

def cricket():
    o = [ball(1, mat("leather", "#C4161C", .34, coat=.55, bump=("n", 28, .10)), sub=6)]
    thread = mat("thread", "#F6E9CF", .7); band = mat("band", "#A81016", .5)
    o.append(torus(.985, .034, band)); o[-1].scale = (1, 1, 2.6)
    n = 44
    for row, z in enumerate((-.118, -.072, -.026, .026, .072, .118)):
        for i in range(n):
            a = 2 * math.pi * (i + (.5 if row % 2 else 0)) / n; r = math.sqrt(1 - z * z) + (.022 if abs(z) < .1 else .012)
            s = ball(1, thread, (r * math.cos(a), r * math.sin(a), z), 2); s.scale = (.015, .046, .014)
            s.rotation_euler = (0.35 if row % 2 else -.35, 0, a); o.append(s)
    for sgn in (1, -1): o.append(torus(1.0, .0055, band, rot=(math.pi / 2, 0, .5 * sgn + .6)))
    H["body"] = group(o); g = group([H["body"]]); pose(g, tilt(SEAM)); return g

def football():
    bm = bmesh.new(); bmesh.ops.create_icosphere(bm, subdivisions=1, radius=1)
    bm.verts.ensure_lookup_table(); V = [v.co.copy() for v in bm.verts]; F = [[v.index for v in f.verts] for f in bm.faces]
    P = lambda a, b: V[a].lerp(V[b], 1 / 3); ps = []
    for f in F:
        a, b, c = f; ps.append(([P(a, b), P(b, a), P(b, c), P(c, b), P(c, a), P(a, c)], 0))
    for v in range(12):
        nb = sorted({x for f in F if v in f for x in f if x != v}); ax = V[v].normalized(); u = (V[nb[0]] - ax * V[nb[0]].dot(ax)).normalized(); w = ax.cross(u)
        nb.sort(key=lambda i: math.atan2(V[i].dot(w), V[i].dot(u))); ps.append(([P(v, i) for i in nb], 1))
    bm.free()
    H["body"] = group(panels(ps, [mat("w", BONE, .4, coat=.35), mat("k", "#1B1D22", .38, coat=.4)], .035, .035)); return group([H["body"]], (18, 12, 28))

def volleyball():
    ps = []
    ax = [Vector((1, 0, 0)), Vector((0, 1, 0)), Vector((0, 0, 1))]
    for k in range(3):
        for s in (1, -1):
            n, u, w = ax[k] * s, ax[(k + 1) % 3], ax[(k + 2) % 3]
            for j in range(3):
                a, b = -1 + 2 * j / 3, -1 + 2 * (j + 1) / 3
                pts = [n + u * a - w, n + u * b - w, n + u * b + w, n + u * a + w]
                ps.append((pts, {0: 0, 1: 1, 2: 2}[k] if j != 1 else 0))
    return group(panels(ps, [mat("w", BONE, .45, coat=.2), mat("y", AMBER, .42, coat=.2), mat("b", "#2A4FA8", .42, coat=.2)], .04, .04), (30, -18, 38))

def basketball():
    bm = bmesh.new(); bmesh.ops.create_icosphere(bm, subdivisions=7, radius=1)
    lay = bm.verts.layers.float.new("groove")
    for v in bm.verts:
        x, y, z = v.co; d = min(abs(z), abs(y), abs(abs(x) - .66 - .10 * (z * z)))
        g = math.exp(-(d / .022) ** 4); v[lay] = g; v.co *= 1 - .022 * g
    m = mat("orange", "#E2661A", .55, coat=.12, bump=("cell", 52, .45)); nt = m.node_tree; b = nt.nodes["Principled BSDF"]
    a = nt.nodes.new("ShaderNodeAttribute"); a.attribute_name = "groove"; mx = nt.nodes.new("ShaderNodeMix"); mx.data_type = "RGBA"
    mx.inputs[6].default_value = lin("#E2661A"); mx.inputs[7].default_value = lin("#17130F")
    nt.links.new(a.outputs["Fac"], mx.inputs[0]); nt.links.new(mx.outputs[2], b.inputs["Base Color"])
    return group([from_bm(bm, "bb", m)], (24, 14, 32))

def trophy():
    g = GOLD(); d = DARK()
    cup = lathe([(0, -.12), (.2, -.12), (.34, -.06), (.52, .12), (.62, .4), (.66, .74), (.69, .98), (.735, 1.0), (.735, 1.04), (.67, 1.04), (.62, .98), (.58, .74), (.54, .42), (.42, .16), (.2, .02), (0, 0)], g)
    stem = lathe([(0, -.66), (.36, -.66), (.36, -.6), (.2, -.54), (.1, -.42), (.09, -.34), (.16, -.29), (.16, -.24), (.09, -.2), (.12, -.13), (0, -.1)], g)
    o = [cup, stem, cyl(.46, .26, d, (0, 0, -.8), bev=.04), cyl(.54, .1, d, (0, 0, -.98), bev=.035), cyl(.475, .06, g, (0, 0, -.8), bev=.01)]
    for s in (1, -1):
        h = torus(.29, .05, g, (s * .68, 0, .58), (math.pi / 2, 0, 0), arc=math.pi * 1.16, start=-math.pi * .58 if s > 0 else math.pi * .42); h.scale = (1, 1.12, 1); o.append(h)
    st = prism(star(.2, .085), .07, d, (0, -.625, .5), (math.radians(80), 0, 0), .02); o.append(st)
    return group(o, (0, 0, 0), (0, 0, -.02), .98)

def tier(color, metal, face, sym="star", rough=.24):
    m = mat("rim", color, rough, metal, coat=.2); f = mat("face", face, .42, .55 if metal else 0, coat=.4)
    rx = (math.pi / 2, 0, 0)
    o = [prism(poly(6, 1.0, math.pi / 6), .3, m, rot=rx, bev=.09), prism(poly(6, .77, math.pi / 6), .1, f, (0, -.15, 0), rx, .045)]
    if sym == "star": o.append(prism(star(.44, .2), .16, m, (0, -.22, -.02), rx, .035))
    else:
        o.append(box(.5, .14, .4, m, (0, -.24, -.12), bev=.07)); o.append(torus(.16, .05, m, (0, -.22, .12), rx, arc=math.pi, start=0))
    return group(o, (8, 0, 24))

def medal():
    g = GOLD(); o = [cyl(.62, .14, g, (0, 0, -.42), (math.pi / 2, 0, 0), bev=.05), torus(.53, .028, g, (0, -.075, -.42), (math.pi / 2, 0, 0)), prism(star(.34, .15), .1, g, (0, -.09, -.43), (math.pi / 2, 0, 0), .025), torus(.1, .03, g, (0, 0, .27), (math.pi / 2, 0, 0))]
    a, k = mat("rib", AMBER, .7, sheen=.4), mat("rib2", "#1D1F24", .7, sheen=.4)
    for s in (1, -1):
        r = math.radians(24 * s); off = .04 if s > 0 else -.02
        o.append(box(.4, .035, 1.0, k, (s * .23, off, .74), (0, r, 0), .012)); o.append(box(.15, .045, 1.002, a, (s * .23, off, .74), (0, r, 0), .012))
    return group(o, (4, 0, 22), (0, 0, -.12), .92)

def stumps():
    w = mat("wood", "#E9B872", .5, coat=.35, bump=("n", 14, .1)); a = mat("band", AMBER2, .4, coat=.4); o = []
    for x in (-.36, 0, .36):
        st = [cyl(.085, 1.9, w, (0, 0, .95), bev=.03), cyl(.0885, .1, a, (0, 0, 1.57), bev=.01), ball(.083, w, (0, 0, 1.88), 4)]
        g = group(st, (0, 0, 0), (x, 0, -.95)); H["stump%d" % round(x * 10)] = g; o.append(g)
    def bail(loc, rot):
        b = [cyl(.05, .17, w, bev=.02), cyl(.032, .36, w, bev=.012), cyl(.052, .03, a, (0, 0, 0), bev=.005)]; return group(b, rot, loc)
    H["bail0"] = bail((-.18, 0, 1.06), (0, 90, 0)); H["bail1"] = bail((.42, -.1, 1.34), (20, 48, 10)); o += [H["bail0"], H["bail1"]]
    t = lathe([(0, -.06), (.74, -.06), (.8, -.02), (.8, .04), (.74, .07), (0, .07)], TURF()); t.location = (0, 0, -.98); o.append(t)
    return group(o, (0, 0, 24), (0, 0, -.1), .86)

def mic():
    d = DARK(); g = GOLD(); mesh = mat("grille", "#C9CCD2", .3, 1, bump=("cell", 26, 1.2))
    head = ball(.47, mesh, (0, 0, .62), 6); head.scale = (1, 1, 1.05)
    o = [head, torus(.475, .055, g, (0, 0, .58)), lathe([(0, -1.2), (.17, -1.2), (.2, -1.15), (.25, -.4), (.34, .16), (.36, .28), (0, .3)], d), cyl(.3, .06, g, (0, 0, .02), bev=.015), box(.11, .08, .26, g, (0, -.27, -.32), (math.radians(4), 0, 0), .035)]
    return group(o, (14, 32, 10), (-.05, 0, .1), .92)

def whistle():
    a = mat("plastic", AMBER, .26, coat=.8); d = DARK()
    body = cyl(.6, .62, a, (0, 0, 0), (math.pi / 2, 0, 0), bev=.08); hole = cyl(.36, .3, d, (0, -.2, 0), (math.pi / 2, 0, 0), bev=.03)
    o = [body, hole, ball(.2, mat("cork", "#D9A56A", .8, bump=("n", 30, .5)), (.04, -.36, -.1), 4), box(1.15, .5, .34, a, (.72, 0, .42), bev=.07), box(.16, .52, .1, d, (.62, 0, .565), bev=.02), torus(.15, .035, mat("st", "#D5D8DD", .2, 1), (-.7, 0, .22), (math.pi / 2, 0, 0))]
    return group(o, (6, -8, 30), (-.26, 0, -.12), .92)

def gavel():
    w = mat("walnut", "#7A4526", .38, coat=.6, bump=("n", 9, .12)); g = GOLD(); ry = (0, math.pi / 2, 0)
    h = [cyl(.33, .86, w, rot=ry, bev=.06), cyl(.37, .13, w, (-.46, 0, 0), ry, bev=.04), cyl(.37, .13, w, (.46, 0, 0), ry, bev=.04), cyl(.345, .07, g, (-.3, 0, 0), ry, bev=.012), cyl(.345, .07, g, (.3, 0, 0), ry, bev=.012), cyl(.075, 1.7, w, (0, 1.0, 0), (math.pi / 2, 0, 0), bev=.03), cyl(.1, .16, g, (0, 1.78, 0), (math.pi / 2, 0, 0), bev=.04)]
    gg = group(h, (24, 0, -52), (-.22, -.1, .3))
    H["head"] = gg
    b = [cyl(.62, .16, w, (-.3, -.1, -.62), bev=.05), cyl(.52, .1, w, (-.3, -.1, -.5), bev=.04), cyl(.535, .03, g, (-.3, -.1, -.545), bev=.005)]
    return group([gg] + b, (0, 0, 0), (-.16, 0, -.14), .8)

def stopwatch():
    s = mat("steel", "#D9DCE1", .22, 1); d = DARK(); a = mat("am", AMBER, .35, coat=.5); w = mat("face", BONE, .5); rx = (math.pi / 2, 0, 0)
    o = [cyl(.82, .3, d, rot=rx, bev=.09), torus(.76, .055, s, (0, -.14, 0), rx), cyl(.7, .06, w, (0, -.13, 0), rx, bev=.01), cyl(.13, .2, s, (0, 0, .92), bev=.03), cyl(.2, .16, a, (0, 0, 1.08), bev=.05), cyl(.075, .2, s, (.62, 0, .68), (0, math.radians(42), 0), bev=.03), cyl(.075, .04, d, (0, -.19, 0), rx, bev=.01)]
    for i in range(12):
        t = math.pi * 2 * i / 12; L = .12 if i % 3 == 0 else .07; o.append(box(.028, .02, L, d, (math.sin(t) * (.62 - L / 2), -.165, math.cos(t) * (.62 - L / 2)), (0, t, 0), .004))
    H["hand"] = group([box(.045, .025, .58, a, (0, 0, .22), bev=.01)], (0, math.degrees(.9), 0), (0, -.18, 0)); o.append(H["hand"])
    return group(o, (6, 0, 24), (0, 0, -.12), .92)

def coins():
    g = GOLD(); o = []; random.seed(4)
    def coin(x, y, z, rot=(0, 0, 0)): o.append(group([cyl(.5, .13, g, bev=.03), torus(.42, .022, g, (0, 0, .065)), prism(star(.24, .1), .04, g, (0, 0, .07), bev=.012)], rot, (x, y, z)))
    for i in range(5): coin(-.36 + random.uniform(-.04, .04), .1 + random.uniform(-.04, .04), -.72 + i * .145, (0, 0, random.random() * 90))
    for i in range(2): coin(.56 + random.uniform(-.03, .03), -.12, -.72 + i * .145, (0, 0, random.random() * 90))
    coin(.5, -.2, .22, (68, 0, 26))
    return group(o, (0, 0, 12), (0, 0, .1), 1.02)

def calendar():
    w = mat("pg", BONE, .55); a = mat("am", AMBER, .4, coat=.4); s = mat("st", "#D5D8DD", .2, 1); d = DARK(); o = [box(1.5, .26, 1.42, w, (0, 0, -.1), bev=.1), box(1.52, .28, .4, a, (0, 0, .46), bev=.1)]
    for x in (-.4, .4): o.append(torus(.13, .038, s, (x, 0, .7), (0, math.pi / 2, 0)))
    for r in range(3):
        for c in range(4):
            hot = (r, c) == (1, 2); o.append(box(.21, .06, .19, a if hot else d if (r * 4 + c) < 7 else mat("g", "#C9C4BA", .6), (-.45 + c * .3, -.13, .06 - r * .28), bev=.03))
    return group(o, (6, 0, 26), (0, 0, 0), .98)

def bell():
    g = mat("bell", AMBER, .3, .25, coat=.6); d = DARK()
    o = [lathe([(0, .82), (.14, .8), (.34, .7), (.5, .46), (.56, .1), (.62, -.24), (.78, -.46), (.8, -.53), (.76, -.57), (.6, -.55), (0, -.5)], g), ball(.19, d, (0, 0, -.6), 4), cyl(.1, .14, g, (0, 0, .88), bev=.04), torus(.12, .035, d, (0, 0, 1.0), (math.pi / 2, 0, 0))]
    return group(o, (8, 18, 10), (0, 0, -.08), .98)

def podium():
    o = []; body = mat("pod", "#4B4E57", .55, coat=.2); top = mat("top", "#6A6E79", .45, coat=.4); g = GOLD(); si = mat("si", "#C7CBD2", .25, 1); br = mat("br", "#C77B45", .3, 1)
    for x, h, m in ((-1.02, 1.05, si), (0, 1.55, g), (1.02, .72, br)):
        i0 = len(o); o.append(box(1.0, 1.0, h, body, (x, 0, h / 2), bev=.05)); o.append(box(.9, .9, .05, top, (x, 0, h + .01), bev=.02)); o.append(box(1.004, .02, .035, m, (x, -.5, h - .09), bev=0))
        n = "1" if m is g else "2" if m is si else "3"
        c = bpy.data.curves.new("n", "FONT"); c.body = n; c.size = .5; c.extrude = .03; c.bevel_depth = .008; c.align_x = "CENTER"; c.align_y = "CENTER"; c.materials.append(m)
        t = bpy.data.objects.new("n", c); bpy.context.scene.collection.objects.link(t); t.location = (x, -.51, h - .43); t.rotation_euler = (math.pi / 2, 0, 0); o.append(t)
        H["pod" + n] = group(o[i0:]); o[i0:] = [H["pod" + n]]
    return group(o, (0, 0, 0), (0, 0, -.72), .82)

def ground():
    """Isometric night ground: turf slab, pitch, boundary, stumps and four floodlights."""
    o = []; stripe = [mat("t1", "#2C8A49", .9, bump=("n", 70, .6)), mat("t2", "#37A058", .9, bump=("n", 70, .6))]; soil = mat("soil", "#33363D", .55, coat=.2); wood = mat("wood", "#EDBE7B", .5); cr = mat("line", "#FFFFFF", .6)
    o.append(box(3.2, 3.2, .34, soil, (0, 0, -.2), bev=.14))
    for i in range(8): o.append(box(3.0 / 8, 3.0, .06, stripe[i % 2], (-1.5 + 3.0 / 8 * (i + .5), 0, 0), bev=0))
    o.append(torus(1.32, .012, cr, (0, 0, .034))); o.append(torus(.74, .006, cr, (0, 0, .034)))
    o.append(box(.34, 1.3, .03, mat("pitch", "#CDAE7C", .85), (0, 0, .03), bev=.005))
    for y in (-.52, .52):
        o.append(box(.34, .014, .012, cr, (0, y * .86, .046), bev=0))
        for x in (-.075, 0, .075): o.append(cyl(.019, .36, wood, (x, y, .22), bev=0, seg=20))
        o.append(cyl(.014, .19, wood, (0, y, .405), (0, math.pi / 2, 0), bev=0, seg=16))
    o.append(ball(.075, mat("lb", "#D21F26", .35, coat=.5), (.3, -.1, .1), 4))
    pole = mat("pole", "#8E939C", .35, .8); H["lamps"] = []
    for sx in (-1, 1):
        for sy in (-1, 1):
            if (sx, sy) == (1, -1): continue
            glow = mat("glow", "#FFE2A0", .3, emit=14)
            b = [cyl(.034, 1.5, pole, (0, 0, .75), r2=.022, bev=0, seg=24), box(.52, .06, .34, soil, (0, 0, 1.6), (math.radians(-26), 0, 0), .03)]
            for i in range(4):
                for j in range(2): b.append(cyl(.045, .03, glow, (-.18 + i * .12, .045 + (j - .5) * .055, 1.6 + (j - .5) * .14), (math.radians(64), 0, 0), bev=0, seg=20))
            o.append(group(b, (0, 0, math.degrees(math.atan2(-sy, -sx)) - 90), (sx * 1.36, sy * 1.36, .02)))
            L = bpy.data.lights.new("s", "SPOT"); L.energy = 90; L.spot_size = math.radians(80); L.spot_blend = .8; L.color = (1, .86, .6); L.shadow_soft_size = .15
            lo = bpy.data.objects.new("s", L); bpy.context.scene.collection.objects.link(lo); lo.location = (sx * 1.2, sy * 1.2, 1.6); lo.rotation_euler = (Vector((0, 0, 0)) - lo.location).to_track_quat("-Z", "Y").to_euler(); o.append(lo); H["lamps"].append((glow, L))
    return group(o, (0, 0, 0), (0, 0, -.42), .62)

def coin():
    g = GOLD(); d = mat("deep", "#C98A1B", .3, .9); rx = (math.pi / 2, 0, 0)
    o = [cyl(.92, .2, g, rot=rx, bev=.05)]
    for s in (1, -1): o.append(torus(.78, .035, g, (0, .1 * s, 0), rx)); o.append(cyl(.74, .02, d, (0, .1 * s, 0), rx, bev=0))
    o.append(prism(star(.46, .21), .09, g, (0, -.11, 0), rx, .02))
    for x in (-.2, 0, .2): o.append(box(.09, .09, .72, g, (x, .11, -.03), bev=.03))
    o.append(box(.56, .09, .08, g, (0, .11, .4), bev=.03))
    return group(o)

KIT = {"coin": coin, "cricket": cricket, "football": football, "volleyball": volleyball, "basketball": basketball, "trophy": trophy, "medal": medal, "stumps": stumps, "mic": mic, "whistle": whistle, "gavel": gavel, "stopwatch": stopwatch, "coins": coins, "calendar": calendar, "bell": bell,
       "tier-gold": lambda: tier("#FFC64D", .92, "#D08A12"), "tier-silver": lambda: tier("#E6E9EE", .9, "#A3A9B4"), "tier-bronze": lambda: tier("#E09A62", .92, "#A35D31"), "tier-locked": lambda: tier("#4A4D55", 0, "#303238", "lock", .5),
       "podium": podium, "ground": ground}
VIEW = {"podium": (0, -9, 3.2, 40, 2.95), "ground": (6.2, -6.2, 6.0, 40, 3.05), "stumps": (0, -8, 1.6, 40, 2.6)}

def area(loc, size, power, color=(1, 1, 1), sy=None):
    L = bpy.data.lights.new("a", "AREA"); L.shape = "RECTANGLE"; L.size = size; L.size_y = sy or size; L.energy = power; L.color = color
    o = bpy.data.objects.new("a", L); bpy.context.scene.collection.objects.link(o); o.location = loc
    o.rotation_euler = (-Vector(loc)).to_track_quat("-Z", "Y").to_euler()

def scene(name, anim=False):
    H.clear(); R0.clear()
    bpy.ops.wm.read_factory_settings(use_empty=True); s = bpy.context.scene
    s.render.engine = "CYCLES"; s.cycles.device = "CPU"; s.cycles.samples = SAMPLES; s.cycles.use_denoising = True; s.cycles.use_adaptive_sampling = True
    s.render.film_transparent = True; s.view_settings.view_transform = "Khronos PBR Neutral"
    w, h = (int(SIZE * 1.35), int(SIZE * .95)) if name == "podium" else (int(SIZE * 1.4), int(SIZE * 1.25)) if name == "ground" else (SIZE, SIZE)
    s.render.resolution_x, s.render.resolution_y = w, h; s.render.image_settings.file_format = "PNG"; s.render.image_settings.color_mode = "RGBA"
    W = bpy.data.worlds.new("w"); s.world = W; W.use_nodes = True; W.node_tree.nodes["Background"].inputs[0].default_value = (.5, .55, .65, 1); W.node_tree.nodes["Background"].inputs[1].default_value = .6
    dim = .32 if name == "ground" else 1
    area((-3.4, -4.2, 5.2), 3.2, 520 * dim, (1, .97, .92)); area((4.6, 3.2, 3.4), 2.2, 620 * dim, (1, .74, .36)); area((4.8, -4.2, .6), 3, 130 * dim, (.72, .82, 1)); area((-4.8, .6, .4), 1.0, 160 * dim, (1, 1, 1), 4); area((0, -7, 3.2), 5, 200 * dim, (1, 1, 1), 1.2); area((0, -1, -4.5), 4, 60 * dim, (1, .85, .65))
    KIT[name.replace("-drop", "")]()
    x, y, z, lens, scale = VIEW.get(name, (0, -8, 1.5, 40, 2.5))
    if anim and name in ("stumps", "gavel"): scale = 3.0
    c = bpy.data.cameras.new("c"); co = bpy.data.objects.new("c", c); s.collection.objects.link(co); s.camera = co
    co.location = (x, y, z); co.rotation_euler = (-Vector((x, y, z))).to_track_quat("-Z", "Y").to_euler()
    c.lens_unit = "FOV"; c.angle = 2 * math.atan(scale / 2 / Vector((x, y, z)).length)
    if not anim:
        s.render.filepath = os.path.join(OUT, name + ".png"); bpy.ops.render.render(write_still=True); return
    s.render.use_persistent_data = True; n, fn = ANIM[name]
    if name == "ground":
        for f in range(n):
            fn(f / n, f, n); s.render.filepath = os.path.join(OUT, name, "%02d.png" % f); bpy.ops.render.render(write_still=True)
        return
    s.render.use_motion_blur = True; s.render.motion_blur_shutter = .55
    for f in range(-1 if name in LOOP else 0, n + 1):
        fn(f / n, f, n); obs = [v for v in H.values() if isinstance(v, bpy.types.Object)]
        for o in obs:
            o.keyframe_insert("location", frame=f + 10); o.keyframe_insert("scale", frame=f + 10)
            o.keyframe_insert("rotation_quaternion" if o.rotation_mode == "QUATERNION" else "rotation_euler", frame=f + 10)
            o.keyframe_insert("hide_render", frame=f + 10)
    for f in range(n):
        s.frame_set(f + 10); s.render.filepath = os.path.join(OUT, name, "%02d.png" % f); bpy.ops.render.render(write_still=True)


clamp = lambda x: max(0., min(1., x))
out3 = lambda x: 1 - (1 - clamp(x)) ** 3
back = lambda x, k=1.9: 1 + (k + 1) * (clamp(x) - 1) ** 3 + k * (clamp(x) - 1) ** 2
R0 = {}

def spin(axis, turn=360):
    def fn(t, f, n):
        r = H["root"]
        if "m" not in R0: R0["m"] = Matrix.LocRotScale(r.location, r.rotation_euler, r.scale)
        rot = Matrix.Rotation(math.radians(turn * t), 4, axis[-1].upper())
        pose(r, R0["m"] @ rot if axis.startswith("l") else rot @ R0["m"])
    return fn

def pose(o, m):
    l, q, c = m.decompose(); o.rotation_mode = "QUATERNION"
    if o.rotation_quaternion.dot(q) < 0: q.negate()
    o.location, o.rotation_quaternion, o.scale = l, q, c

SEAM = (0, 101, 12)
def tilt(e): return Matrix.Rotation(math.radians(e[2]), 4, "Z") @ Matrix.Rotation(math.radians(e[1]), 4, "Y") @ Matrix.Rotation(math.radians(e[0]), 4, "X")

def roll(e, turn):
    """Rotate the ball about its own tilted axis, the way a seam-up delivery or a struck pass travels."""
    def fn(t, f, n):
        pose(H["root"], tilt(e)); pose(H["body"], Matrix.Rotation(math.radians(turn * t), 4, "Z"))
    return fn

def drop(e, turn):
    """Fall, squash on contact, bounce three times, spin bleeding off with each contact."""
    def fn(t, f, n):
        r, g, h, u = .52, 17., 2.6, t * 1.62
        t0 = math.sqrt(2 * h / g); y, v, k = 0, 0, 0
        if u < t0: y, v = h - .5 * g * u * u, -g * u
        else:
            u -= t0; vv = math.sqrt(2 * g * h) * .56
            while k < 3 and u > 2 * vv / g: u -= 2 * vv / g; vv *= .5; k += 1
            if k < 3: y, v = vv * u - .5 * g * u * u, vv - g * u
        near = math.exp(-(max(y, 0) / .1) ** 2); hit = min(1, abs(v) / 9)
        sq = 1 - .3 * near * hit + .13 * (1 - near) * min(1, abs(v) / 9)
        wide = 1 / math.sqrt(sq)
        pose(H["root"], Matrix.Translation((0, 0, -1.2 + r * sq + max(y, 0))) @ Matrix.Diagonal((wide * r, wide * r, sq * r, 1)) @ tilt(e))
        pose(H["body"], Matrix.Rotation(math.radians(turn * (out3(t * 1.02) - 1)), 4, "Z"))
    return fn

def a_stumps(t, f, n):
    if "ball" not in H: H["ball"] = ball(.17, mat("bl", "#C4161C", .34, coat=.55), sub=5)
    hit = .2; u = clamp((t - hit) / (1 - hit)); b = H["ball"]
    if t < hit: b.location = (-.9 + .9 * t / hit, -1.6 + 1.45 * t / hit, -.75 + .75 * math.sin(math.pi * .62 * t / hit))
    else: b.location = (.15 + u * 1.7, -.2 - u * .5, .69 + u * .5 - 2.6 * u * u)
    b.hide_render = u > .62 or f == 0
    for k, lean, yaw in (("stump0", -34, 5), ("stump4", -8, 22), ("stump-4", -4, -9)):
        H[k].rotation_euler = (math.radians(lean) * back(u * 2.6, 2.6), math.radians(yaw) * back(u * 2.6, 2.6), 0)
    for k, x, vx, vz, sp in (("bail0", -.18, -.75, 1.75, 620), ("bail1", .18, .95, 2.05, -760)):
        w = u * 1.02; H[k].location = (x + vx * w, -.35 * w, 1.06 + vz * w - 2.3 * w * w)
        H[k].rotation_euler = (math.radians(sp * .4 * w), math.radians(90 + sp * w), math.radians(sp * .2 * w))

def a_gavel(t, f, n):
    h = H["head"]
    if t < .35: a = 30 * out3(t / .35)
    elif t < .5: a = 30 - 52 * ((t - .35) / .15) ** 2
    else: u = (t - .5) / .5; a = -22 + 22 * back(u, 1.2)
    h.rotation_euler = (math.radians(24 + a), 0, math.radians(-52))
    h.location = (-.22, -.1, .3 + max(0, a) * .006 + min(0, a) * .004)

def a_bell(t, f, n): H["root"].rotation_euler = (math.radians(8), math.radians(18 + 30 * math.sin(t * math.pi * 6) * (1 - t) ** 1.5), math.radians(10))
def a_watch(t, f, n): H["hand"].rotation_euler = (0, 2 * math.pi * t, 0)
def a_podium(t, f, n):
    for k, d in (("pod3", 0), ("pod2", .14), ("pod1", .3)):
        v = max(.02, back((t * n / (n - 1) - d) / .55, 1.3)); H[k].scale = (1, 1, v)
def a_ground(t, f, n):
    for i, (m, L) in enumerate(H["lamps"]):
        on = 1 if f > i else 0; L.energy = 90 * on; m.node_tree.nodes["Principled BSDF"].inputs["Emission Strength"].default_value = 14 * on
    if f == 0:
        for o in bpy.data.objects:
            if o.type == "LIGHT" and o.data.type == "AREA": o.data.energy *= .45
        bpy.context.scene.world.node_tree.nodes["Background"].inputs[1].default_value = .3

LOOP = {"cricket", "football", "coin", "trophy", "tier-gold", "stopwatch"}
ANIM = {"cricket": (48, roll(SEAM, 180)), "football": (48, roll((0, 64, 16), 360)), "cricket-drop": (48, drop(SEAM, 300)), "football-drop": (48, drop((0, 64, 16), 300)), "coin": (24, spin("lx")), "trophy": (32, spin("wz")), "tier-gold": (32, spin("wz")),
        "stumps": (28, a_stumps), "gavel": (24, a_gavel), "bell": (24, a_bell), "stopwatch": (24, a_watch), "podium": (18, a_podium), "ground": (4, a_ground)}

os.makedirs(OUT, exist_ok=True)
if ONLY and ONLY[0] == "--anim":
    for n in (ONLY[1:] or ANIM): scene(n, True)
else:
    for n in (ONLY or KIT): scene(n)
