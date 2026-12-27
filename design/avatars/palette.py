SKIN = {
    "fair": ("#F2C1A0", "#D99C78", "#A35F40", "#FEE0CB", "#DB6F56", "#BE7262", "#D6907F", "#F4C9BA"),
    "light": ("#EDB994", "#D2946D", "#9A5A3B", "#FBDAC0", "#D26B50", "#B76B59", "#CF8875", "#F1C2B1"),
    "wheat": ("#E3A97F", "#C98A60", "#8A4F32", "#F5CBA6", "#C8604A", "#A8654F", "#C07F69", "#E9B7A2"),
    "tan": ("#D0935F", "#AF7346", "#74412A", "#E9BA8C", "#B85A40", "#9E5946", "#B7735E", "#E0A892"),
    "brown": ("#B87C52", "#98603C", "#5F3520", "#DCA57A", "#A8503A", "#8C4C3C", "#A7624F", "#DBA08C"),
    "deep": ("#8E5A39", "#704328", "#432414", "#B67F57", "#8A3E2C", "#74392E", "#935245", "#C98A7B"),
    "dark": ("#6E4229", "#54301D", "#2F190F", "#966345", "#6E3022", "#5E2F27", "#7E463B", "#B87C6E"),
}

HAIR = {
    "black": ("#120D0F", ["#070506", "#1D1618", "#2B2225"], ["#40353A", "#54474C"], ["#7D6F74", "#9A8C90"]),
    "darkbrown": ("#2A1A14", ["#1A0F0B", "#2A1A13", "#38241B"], ["#4F3529", "#634536"], ["#8A6654", "#A07A66"]),
    "brown": ("#4A2F1D", ["#36200F", "#452A18", "#563722"], ["#7A5335", "#8E6442"], ["#B58A60", "#C79C70"]),
    "lightbrown": ("#71502F", ["#573B20", "#694828", "#7E5A36"], ["#9C7347", "#AF8656"], ["#D1AB79", "#DDBB8B"]),
    "blond": ("#B98A48", ["#94692F", "#A87B3B", "#BE9150"], ["#D3A965", "#DFBA78"], ["#F1D69D", "#F8E4B6"]),
    "ginger": ("#9C4419", ["#7C3110", "#8E3B14", "#AE5120"], ["#C8692F", "#D98044"], ["#F0A468", "#E59350"]),
    "grey": ("#6E6B6C", ["#514E50", "#625F61", "#7B7879"], ["#9A9798", "#ABA8A9"], ["#D2CFD0", "#E2E0E0"]),
    "salt": ("#3A3435", ["#272223", "#383233", "#4A4344"], ["#6F6869", "#837C7D"], ["#B5AFB0", "#CBC6C7"]),
}

EYES = {
    "dark": ("#2A140C", "#5E3520"),
    "brown": ("#3B2015", "#7A4A2C"),
    "hazel": ("#5A4422", "#9C8146"),
    "green": ("#41603F", "#8FB07F"),
    "blue": ("#2F6E9E", "#8CC8E6"),
    "grey": ("#4A6472", "#A3BCC6"),
}

KIT = {
    "india": dict(shirt=("#2F7FE0", "#1A4FA8"), neck="v", trim=["#F08A3C", "#FFFFFF", "#1F6B45"]),
    "india-orange": dict(shirt=("#2F7FE0", "#1A4FA8"), sleeve=("#F08A3C", "#DB7429"), neck="v", trim=["#F08A3C", "#FFFFFF", "#1F6B45"]),
    "india-sky": dict(shirt=("#5FB6F2", "#2F82CC"), neck="polo", collar=("#1E3F94", "#18347C"), edge="#F08A3C"),
    "india-test": dict(shirt=("#FCFBF7", "#CFD5DE"), neck="v", trim=["#1E4FA8", "#FFFFFF", "#F08A3C"]),
    "australia": dict(shirt=("#FFCB26", "#E59C0C"), neck="polo", collar=("#128A46", "#0C6B35"), edge="#FFD84A"),
    "australia-green": dict(shirt=("#15804A", "#0B5530"), neck="v", trim=["#FFCB26", "#FFFFFF", "#FFCB26"]),
    "australia-test": dict(shirt=("#FCFBF7", "#CFD5DE"), neck="v", trim=["#128A46", "#FFCB26", "#128A46"]),
    "england": dict(shirt=("#27408F", "#16255C"), neck="v", trim=["#D83A3A", "#FFFFFF", "#D83A3A"]),
    "england-red": dict(shirt=("#D94141", "#A42323"), neck="polo", collar=("#1F3376", "#16255C"), edge="#FFFFFF"),
    "england-test": dict(shirt=("#FCFBF7", "#CFD5DE"), neck="polo", collar=("#FFFFFF", "#E8ECF1"), edge="#1C3A8C"),
    "newzealand": dict(shirt=("#2B2E34", "#131519"), neck="polo", collar=("#17191D", "#0E1013"), edge="#D9DEE4"),
    "newzealand-teal": dict(shirt=("#7FD0CB", "#3C9C97"), neck="v", trim=["#17191D", "#F4F4F2", "#17191D"]),
    "southafrica": dict(shirt=("#1B7A4B", "#0C4F2E"), neck="polo", collar=("#FFCB26", "#E5AB12"), edge="#0C4F2E"),
    "southafrica-test": dict(shirt=("#FCFBF7", "#CFD5DE"), neck="v", trim=["#1B7A4B", "#FFCB26", "#1B7A4B"]),
    "pakistan": dict(shirt=("#1F8A55", "#0E5836"), neck="v", trim=["#F4F4F2", "#0E5836", "#F4F4F2"]),
    "pakistan-lime": dict(shirt=("#5DBB4B", "#2F8A3A"), neck="polo", collar=("#0F5A38", "#0A4429"), edge="#F4F4F2"),
    "westindies": dict(shirt=("#8C2438", "#5C1323"), neck="v", trim=["#F2B632", "#FFFFFF", "#F2B632"]),
    "westindies-test": dict(shirt=("#FCFBF7", "#CFD5DE"), neck="polo", collar=("#FFFFFF", "#E8ECF1"), edge="#8C2438"),
    "srilanka": dict(shirt=("#24489C", "#152C68"), neck="polo", collar=("#F2B632", "#DB9A1C"), edge="#152C68"),
    "afghanistan": dict(shirt=("#2C6BD0", "#173F8A"), neck="v", trim=["#D83A3A", "#FFFFFF", "#1E8A57"]),
    "bangladesh": dict(shirt=("#12714A", "#07472D"), neck="v", trim=["#D83A3A", "#FFFFFF", "#D83A3A"]),
}
