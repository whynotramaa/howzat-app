def player(name, **look):
    return dict(name=name, **look)


BATTERS = [
    player("kohli", skin="wheat", style="quiff", height=28, lump=5, lean=0.13, beard="full", brow=dict(thick=1.05), kit="india"),
    player("tendulkar", skin="tan", style="curly", line="low", height=38, beard="shadow", mouth="smile", kit="india-sky", jaw=0.98, chin=-4, nose=(22, 1), brow=dict(thick=0.95)),
    player("ponting", skin="light", hair="brown", eyes="blue", style="fringe", line="straight", height=44, lean=-0.08, mouth="grin", mouth_width=0.9, kit="australia", cheek=0.97, jaw=0.92, eye=(16, 5.8), brow=dict(thick=0.75, arch=0.5), age=1, nose=(21, 3)),
    player("smith", skin="fair", hair="lightbrown", eyes="blue", style="swept", line=("receding", -4), height=42, lean=-0.1, mouth="smirk", beard="stubble", kit="australia-test", cheek=1.02, jaw=0.97, eye=(16.5, 6.2), brow=dict(thick=0.65, arch=0.7, cock=3), gap=-2),
    player("root", skin="fair", hair="blond", eyes="blue", style="part", part=0.7, height=38, mouth="smile", kit="england", cheek=0.96, jaw=0.88, chin=4, eye=(17, 7.4), brow=dict(thick=0.6), nose=(19, 2)),
    player("clarke", skin="light", hair="lightbrown", eyes="hazel", style="spiky", height=36, lump=7, mouth="grin", mouth_width=0.95, beard="stubble", kit="australia-green", cheek=0.98, jaw=0.95, brow=dict(thick=0.75)),
    player("lara", skin="deep", eyes="dark", style="crop", height=50, mouth="beam", beard="goatee", kit="westindies", jaw=0.94, nose=(26, 0), brow=dict(thick=0.8)),
    player("richards", skin="dark", eyes="dark", style="crop", height=60, wear="cap-maroon", mouth="smirk", beard="circle", kit="westindies-test", cheek=1.03, jaw=1.03, nose=(28, 2), brow=dict(thick=0.9), lid=1),
    player("dravid", skin="wheat", eyes="dark", style="part", part=0.28, line="peak", height=36, mouth="smile", kit="india-test", cheek=0.96, jaw=0.9, chin=6, nose=(20, 5), beard="shadow"),
    player("sehwag", skin="tan", eyes="dark", style="crop", line="receding", height=52, mouth="grin", kit="india-sky", cheek=1.08, jaw=1.08, chin=-2, nose=(24, 1), brow=dict(thick=0.95), beard="shadow"),
    player("rohit", skin="tan", style="swept", line="straight", height=38, lean=-0.1, beard="short", mouth="smile", kit="india-orange", cheek=1.08, jaw=1.1, chin=-3, eye=(17, 6.6), lid=1.5, nose=(23, 1), brow=dict(thick=0.9, arch=0.7)),
    player("gavaskar", skin="tan", eyes="dark", style="part", part=0.3, line="low", height=36, wide=1.07, beard="shadow", mouth="calm", kit="india-test", cheek=1.02, jaw=0.98, nose=(23, 2), brow=dict(thick=1.1), burn=200),
    player("de-villiers", skin="light", hair="brown", eyes="green", style="spiky", height=38, lump=6, beard="scruff", mouth="beam", kit="southafrica", cheek=0.97, jaw=0.94, chin=3, brow=dict(thick=0.8), nose=(20, 3)),
    player("amla", skin="tan", eyes="dark", style="shaved", beard="long", mouth="calm", kit="southafrica-test", gloss=0.42, cheek=1.02, brow=dict(thick=1.05), nose=(23, 3)),
    player("williamson", skin="fair", hair="blond", eyes="blue", style="swept", line="round", height=40, lean=0.08, beard="full", beard_color="ginger", mouth="smile", kit="newzealand", cheek=0.96, jaw=0.93, eye=(16.5, 6.6), brow=dict(thick=0.6)),
    player("babar", skin="wheat", eyes="hazel", style="quiff", line="straight", height=30, lean=-0.1, lump=6, beard="short", mouth="calm", kit="pakistan", cheek=1, jaw=0.95, brow=dict(thick=0.95), nose=(21, 3)),
    player("gayle", skin="deep", eyes="dark", style="dreads", line="straight", height=42, back="dreads", wear="band-red", beard="circle", mouth="grin", kit="westindies", cheek=1.04, jaw=1.02, nose=(28, 1), lid=1.5, earring=True),
    player("gill", skin="wheat", eyes="dark", style="fringe", line=("round", -3), height=30, lean=0.12, lump=6, ragged=9, beard="stubble", mouth="smile", kit="india", cheek=0.96, jaw=0.9, brow=dict(thick=1), nose=(20, 1)),
    player("warner", skin="light", hair="darkbrown", eyes="hazel", style="crop", line="receding", height=54, beard="handlebar", mouth="smirk", kit="australia", cheek=1.04, jaw=1.06, chin=-3, brow=dict(thick=0.8, arch=0.6), age=1),
    player("pietersen", skin="fair", hair="darkbrown", eyes="green", style="spiky", line="high", height=34, lump=11, mouth="grin", beard="goatee", kit="england-red", cheek=1.0, jaw=0.98, chin=5, earring=True, brow=dict(thick=0.8)),
]

BOWLERS = [
    player("bumrah", skin="brown", eyes="dark", style="swept", line="low", height=32, wide=1.07, lump=6, lean=0.18, beard="full", mouth="beam", kit="india-orange", cheek=0.98, nose=(24, 4), burn=215, fade=0.9),
    player("starc", skin="fair", hair="brown", eyes="blue", style="swept", line=("peak", -4), height=32, lump=8, lean=0.1, beard="stubble", mouth="grin", mouth_width=0.88, kit="australia", cheek=0.94, jaw=0.9, chin=9, nose=(20, 5), brow=dict(thick=0.7, arch=0.6)),
    player("warne", skin="light", hair="blond", eyes="blue", style="spiky", line="round", height=36, lump=8, mouth="smirk", beard="shadow", zinc="lips", kit="australia-test", cheek=1.07, jaw=1.06, brow=dict(thick=0.8, arch=1.2), earring=True, lid=1),
    player("mcgrath", skin="fair", hair="darkbrown", eyes="blue", style="part", part=0.3, line="straight", height=42, mouth="firm", kit="australia-green", cheek=0.92, jaw=0.88, chin=9, nose=(19, 7), brow=dict(thick=0.8, tilt=-1.5), age=1),
    player("muralitharan", skin="deep", eyes="dark", style="curly", line="round", height=44, lump=0.85, wide=1.02, mouth="beam", kit="srilanka", cheek=1.03, jaw=0.98, eye=(18.5, 8.8), nose=(26, 1), beard="shadow", brow=dict(rise=2)),
    player("wasim", skin="wheat", eyes="dark", style="fringe", line="straight", height=30, wide=1.09, lump=5, lean=0.14, back="mullet", mouth="smirk", kit="pakistan-lime", cheek=0.95, jaw=0.94, chin=5, nose=(21, 5), brow=dict(thick=1), beard="shadow"),
    player("steyn", skin="light", hair="brown", eyes="blue", style="spiky", line="receding", height=40, lump=9, beard="scruff", mouth="firm", kit="southafrica-test", cheek=0.96, jaw=0.94, chin=4, brow=dict(thick=0.85, tilt=-3, arch=0.6), eye=(17, 6.4)),
    player("anderson", skin="fair", hair="darkbrown", eyes="blue", style="quiff", line="round", height=26, lump=7, lean=-0.12, beard="stubble", mouth="calm", kit="england-test", cheek=0.95, jaw=0.93, brow=dict(thick=0.8), nose=(20, 3)),
    player("kumble", skin="tan", eyes="dark", style="part", part=0.72, line="straight", height=38, beard="moustache", glasses="thin", mouth="smile", kit="india-test", cheek=1, jaw=0.96, chin=4, nose=(23, 4)),
    player("malinga", skin="brown", hair="darkbrown", eyes="dark", style="curly", line="straight", height=30, wide=1.16, back="curls", mouth="grin", beard="stubble", kit="srilanka", cheek=1.04, jaw=1.02, chin=-2, nose=(27, 1), earring=True, brow=dict(thick=0.95)),
    player("rashid", skin="light", hair="black", eyes="hazel", style="quiff", line="straight", height=26, lump=6, lean=0.15, beard="short", mouth="grin", kit="afghanistan", cheek=0.98, jaw=0.94, nose=(22, 4), brow=dict(thick=1)),
    player("cummins", skin="fair", hair="lightbrown", eyes="blue", style="part", part=0.3, line="round", height=32, lump=5, mouth="beam", beard="shadow", kit="australia", cheek=0.99, jaw=1.02, chin=5, brow=dict(thick=0.8, arch=0.8), eye=(18, 7.4)),
    player("boult", skin="light", hair="darkbrown", eyes="brown", style="quiff", line=("round", 4), height=24, lump=4, lean=0.2, mouth="grin", beard="shadow", kit="newzealand", cheek=0.96, jaw=0.92, chin=5, ear=1.15, brow=dict(thick=0.95, arch=0.5), age=1),
    player("lee", skin="fair", hair="blond", eyes="blue", style="spiky", line="straight", height=30, lump=12, mouth="beam", kit="australia-green", cheek=0.98, jaw=0.98, chin=3, brow=dict(thick=0.75), beard="shadow", gloss=1.4),
    player("akhtar", skin="wheat", eyes="dark", style="part", part=0.5, line="straight", height=30, wide=1.1, lump=5, back="long", mouth="firm", kit="pakistan", cheek=1.03, jaw=1.02, nose=(24, 3), beard="stubble", brow=dict(thick=1.05, tilt=-2)),
    player("ambrose", skin="dark", eyes="dark", style="crop", line="high", height=46, mouth="firm", kit="westindies", cheek=0.9, jaw=0.88, chin=12, nose=(27, 5), beard="moustache", wear="band-blue", brow=dict(thick=0.8, arch=0.7), lid=1.5),
    player("rabada", skin="dark", eyes="dark", style="crop", line="straight", height=42, beard="short", mouth="grin", kit="southafrica", cheek=0.98, jaw=0.95, nose=(27, 1), brow=dict(thick=0.85)),
    player("lyon", skin="fair", hair="brown", eyes="blue", style="shaved", gloss=0.32, beard="short", mouth="smirk", kit="australia-test", cheek=1.02, jaw=1, nose=(22, 5), brow=dict(thick=0.75), ear=1.1),
    player("harbhajan", skin="wheat", eyes="dark", wear="patka", beard="full", mouth="grin", kit="india-sky", cheek=0.98, jaw=0.95, nose=(22, 4), fade=0, brow=dict(thick=1)),
    player("kuldeep", skin="brown", eyes="dark", style="spiky", line="straight", height=32, lump=8, lean=0.1, mouth="smile", beard="stubble", kit="india", cheek=0.94, jaw=0.86, chin=1, eye=(17.5, 7.8), nose=(23, 1), earring="both"),
]

ALL_ROUNDERS = [
    player("stokes", skin="fair", hair="ginger", eyes="blue", style="spiky", line="straight", height=36, lump=8, beard="full", mouth="calm", kit="england-test", freckles=26, brow=dict(thick=0.75, arch=0.8)),
    player("kapil", skin="tan", eyes="dark", style="part", part=0.35, line="low", height=32, wide=1.1, lump=6, beard="moustache", mouth="beam", kit="india-test", cheek=0.98, jaw=0.96, chin=6, nose=(23, 3), burn=212, fade=0.85),
    player("imran", skin="light", hair="darkbrown", eyes="hazel", style="part", part=0.42, line="straight", height=28, wide=1.13, lump=7, back="bob", mouth="calm", kit="pakistan", cheek=0.96, jaw=0.97, chin=8, nose=(22, 6), brow=dict(thick=1.05, arch=0.7), age=1),
    player("botham", skin="fair", hair="lightbrown", eyes="blue", style="fringe", line="straight", height=32, wide=1.12, lump=7, lean=-0.12, back="mullet", beard="handlebar", mouth="grin", kit="england-test", cheek=1.07, jaw=1.06, brow=dict(thick=0.85)),
    player("kallis", skin="light", hair="lightbrown", eyes="blue", style="crop", line="receding", height=50, beard="shadow", mouth="calm", kit="southafrica", cheek=1.1, jaw=1.14, chin=1, brow=dict(thick=0.8, arch=0.5), nose=(23, 3)),
    player("sobers", skin="deep", eyes="dark", style="curly", line="round", height=46, lump=0.8, wide=1.02, mouth="grin", beard="moustache", kit="westindies-test", cheek=0.95, jaw=0.91, chin=5, nose=(26, 2)),
    player("hadlee", skin="fair", hair="darkbrown", eyes="blue", style="part", part=0.68, line="high", height=36, beard="moustache", mouth="firm", kit="newzealand-teal", cheek=0.92, jaw=0.9, chin=8, nose=(20, 7), brow=dict(thick=0.85), age=1),
    player("flintoff", skin="fair", hair="lightbrown", eyes="blue", style="crop", line="straight", height=46, beard="stubble", mouth="beam", kit="england", cheek=1.08, jaw=1.12, chin=6, brow=dict(thick=0.8), earring=True, nose=(23, 3)),
    player("jadeja", skin="brown", eyes="dark", style="quiff", line="straight", height=26, lump=5, lean=-0.18, back=None, beard="handlebar", mouth="smirk", kit="india", cheek=0.98, jaw=0.96, nose=(23, 3), brow=dict(thick=1.05), fade=0.35, earring=True),
    player("pandya", skin="brown", eyes="dark", style="spiky", line="straight", height=28, lump=9, lean=0.14, beard="circle", mouth="smirk", kit="india-orange", cheek=0.95, jaw=0.9, chin=3, nose=(23, 1), earring="both", fade=0.3, brow=dict(thick=0.95, cock=3)),
    player("shakib", skin="tan", eyes="dark", style="swept", line="round", height=38, lean=0.1, mouth="calm", beard="stubble", kit="bangladesh", cheek=1.06, jaw=1.04, chin=-3, nose=(24, 1), brow=dict(thick=1), lid=1),
    player("watson", skin="fair", hair="blond", eyes="blue", style="crop", line="round", height=44, mouth="grin", kit="australia", cheek=1.05, jaw=1.1, chin=5, brow=dict(thick=0.75), beard="shadow"),
    player("symonds", skin="tan", hair="darkbrown", eyes="brown", style="dreads", line="straight", height=40, back="dreads", zinc="lips", mouth="calm", beard="goatee", kit="australia-green", cheek=1.06, jaw=1.07, nose=(26, 2)),
    player("yuvraj", skin="wheat", eyes="dark", style="spiky", line="straight", height=30, lump=8, mouth="beam", beard="stubble", kit="india-sky", cheek=1, jaw=0.98, chin=5, nose=(22, 3), brow=dict(thick=1), wear="band-blue"),
    player("afridi", skin="light", eyes="hazel", style="fringe", line="straight", height=28, wide=1.09, lump=6, lean=-0.16, back="bob", beard="full", mouth="grin", kit="pakistan-lime", cheek=0.97, jaw=0.95, nose=(22, 5), brow=dict(thick=1.05)),
    player("maxwell", skin="fair", hair="brown", eyes="blue", style="swept", line=("receding", -8), height=44, lean=0.06, beard="full", mouth="grin", kit="australia", cheek=1.04, jaw=1.05, brow=dict(thick=0.8, cock=3)),
    player("vettori", skin="fair", hair="brown", eyes="blue", style="part", part=0.55, line="round", height=32, wide=1.07, lump=6, glasses="thin", beard="full", mouth="calm", kit="newzealand", cheek=0.94, jaw=0.9, chin=5, brow=dict(thick=0.75), burn=205),
    player("russell", skin="dark", eyes="dark", style="crop", line="straight", height=30, wide=0.95, mouth="beam", beard="chinstrap", kit="westindies", cheek=1.05, jaw=1.06, nose=(28, 0), earring="both", brow=dict(thick=0.85)),
    player("ashwin", skin="deep", eyes="dark", style="part", part=0.7, line=("round", 3), height=38, beard="short", mouth="smile", kit="india-test", cheek=1, jaw=0.98, chin=4, nose=(25, 4), lid=1),
    player("jayasuriya", skin="brown", eyes="dark", style="crop", line="high", height=48, beard="goatee", mouth="grin", kit="srilanka", cheek=1.03, jaw=0.99, nose=(25, 2), brow=dict(thick=0.9), age=1),
]

KEEPERS = [
    player("dhoni", skin="tan", eyes="dark", style="part", part=0.48, line="straight", height=30, wide=1.12, lump=5, back="long", mouth="smile", kit="india-sky", cheek=1, jaw=0.98, chin=3, nose=(23, 2), beard="shadow", brow=dict(thick=1)),
    player("gilchrist", skin="fair", hair="darkbrown", eyes="hazel", style="crop", line="round", height=44, mouth="beam", kit="australia", cheek=0.97, jaw=0.9, chin=2, ear=1.35, nose=(21, 4), brow=dict(thick=0.8), age=1),
    player("sangakkara", skin="brown", eyes="dark", style="part", part=0.3, line="round", height=36, mouth="grin", beard="stubble", kit="srilanka", cheek=0.96, jaw=0.94, chin=5, nose=(23, 3), brow=dict(thick=0.95)),
    player("pant", skin="wheat", eyes="dark", style="fringe", line="low", height=34, wide=1.08, lump=8, lean=0.05, ragged=10, mouth="beam", beard="stubble", kit="india", cheek=1.09, jaw=1.03, chin=-5, eye=(18, 7.8), nose=(23, 0)),
    player("de-kock", skin="fair", hair="blond", eyes="blue", style="fringe", line="round", height=38, lump=7, lean=0.14, mouth="calm", beard="stubble", kit="southafrica", cheek=0.99, jaw=0.94, brow=dict(thick=0.6), lid=1),
    player("buttler", skin="light", hair="darkbrown", eyes="blue", style="quiff", line="peak", height=28, lump=5, lean=0.1, mouth="smile", beard="shadow", kit="england-red", cheek=0.98, jaw=0.93, brow=dict(thick=1), nose=(20, 1)),
    player("mccullum", skin="light", hair="lightbrown", eyes="blue", style="shaved", gloss=0.3, beard="scruff", mouth="grin", kit="newzealand", cheek=1.07, jaw=1.08, chin=-1, brow=dict(thick=0.8, arch=0.6), nose=(23, 2), wear=None),
    player("boucher", skin="light", hair="brown", eyes="green", style="crop", line="straight", height=48, mouth="firm", kit="southafrica-test", beard="goatee", cheek=1.05, jaw=1.08, chin=2, brow=dict(thick=0.85, tilt=-2), nose=(23, 3)),
    player("healy", skin="fair", hair="lightbrown", eyes="blue", style="fringe", line="low", height=36, wide=1.07, lump=5, lean=-0.06, wear="cap-green", beard="moustache", mouth="grin", kit="australia-test", cheek=1, jaw=0.95, brow=dict(thick=0.75), burn=200),
    player("rizwan", skin="light", eyes="hazel", style="fringe", line="straight", height=42, lean=0.08, beard="long", mouth="smile", kit="pakistan", cheek=0.97, nose=(22, 4), brow=dict(thick=0.95)),
]

PLAYERS = {
    "cricket": {"batter": BATTERS, "bowler": BOWLERS, "all_rounder": ALL_ROUNDERS, "keeper": KEEPERS},
}
