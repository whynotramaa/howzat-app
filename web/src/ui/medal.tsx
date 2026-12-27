import { useId } from "react";

const metals = {
  bronze: ["#FFD9B0", "#C9793B", "#7A3E17", "#F0A868"],
  silver: ["#FFFFFF", "#AEB9C4", "#5E6A76", "#E3EAF0"],
  gold: ["#FFF3C2", "#E2AE3A", "#8E5E0D", "#FFD976"],
  black: ["#8D93A1", "#3B404B", "#15171C", "#666C7A"],
} as const;

const enamels = {
  ember: ["#FF9A4D", "#B23A08"],
  sky: ["#5AA9F2", "#14438C"],
  plum: ["#A874E8", "#46208C"],
  blood: ["#F0605B", "#7E0F1C"],
  night: ["#4B62A8", "#121A3E"],
  teal: ["#3FBFB4", "#07504F"],
  violet: ["#7F7BEA", "#26216E"],
  leaf: ["#6CC25C", "#1B5A22"],
  pine: ["#2FA37A", "#063B2C"],
  rust: ["#E8804A", "#6B2413"],
  rose: ["#EE6FA4", "#7D1548"],
  ice: ["#8FD3EE", "#1D6485"],
  sun: ["#F7C948", "#A35A05"],
} as const;

const mid = 60;
const line = (points: number[][]) =>
  `M${points.map(([x = 0, y = 0]) => `${x.toFixed(1)} ${y.toFixed(1)}`).join("L")}Z`;
const around = (steps: number, reach: (turn: number, i: number) => number, start = 0) =>
  line(
    Array.from({ length: steps }, (_, i) => {
      const turn = start + (i / steps) * Math.PI * 2;
      const size = reach(turn, i);
      return [mid + size * Math.sin(turn), mid - size * Math.cos(turn)];
    }),
  );
const lobes = (count: number, depth: number) =>
  around(180, (turn) => 47 + depth * Math.cos(turn * count));
const burst = (points: number, inner: number) => around(points * 2, (_, i) => (i % 2 ? inner : 52));
const sides = (count: number, start = 0) => around(count, () => 51, start);

const forms = {
  coin: around(120, () => 49),
  flower: lobes(8, 3.5),
  seal: lobes(18, 2),
  petals: lobes(5, 5),
  star: burst(5, 32),
  sun: burst(16, 43),
  spark: burst(9, 38),
  decagon: sides(10, Math.PI / 10),
  octagon: sides(8, Math.PI / 8),
  hexagon: sides(6),
  pentagon: sides(5),
  diamond:
    "M60 6Q64 6 67 9L111 53Q118 60 111 67L67 111Q60 118 53 111L9 67Q2 60 9 53L53 9Q56 6 60 6Z",
  shield: "M60 8Q82 18 106 17V58Q106 94 60 114Q14 94 14 58V17Q38 18 60 8Z",
  kite: "M60 6L104 34L94 86L60 114L26 86L16 34Z",
  arch: "M16 106V54A44 46 0 0 1 104 54V106L60 114Z",
} as const;

const leaves = (side: 1 | -1) =>
  Array.from({ length: 5 }, (_, i) => {
    const turn = 0.5 + i * 0.42;
    const [x, y] = [30 + side * 23 * Math.sin(turn), 30 + 23 * Math.cos(turn)];
    const lean = side * (turn + 0.5);
    const [u, v] = [Math.cos(lean) * side * 3.2, -Math.sin(lean) * side * 3.2];
    const [p, q] = [Math.sin(lean) * 5.5, -Math.cos(lean) * -5.5];
    return `M${x - p} ${y - q}Q${x + u} ${y + v} ${x + p} ${y + q}Q${x - u} ${y - v} ${x - p} ${y - q}Z`;
  }).join("");

const ball = (x: number, y: number, r: number) =>
  `M${x - r} ${y}a${r} ${r} 0 1 0 ${2 * r} 0a${r} ${r} 0 1 0 ${-2 * r} 0Z`;

type Art = { solid?: string; stroke?: string; fine?: string; cut?: string; turn?: number };

const art = {
  sunrise: {
    solid: "M16 38a14 14 0 0 1 28 0z",
    stroke: "M30 18v-6M17.5 23.500l-4.5-4.500M42.5 23.500l4.5-4.500M9 44h42M17 50h26",
  },
  wreath: { solid: leaves(1) + leaves(-1) },
  studs: { fine: "M14 14l3 3M46 14l-3 3M14 46l3-3M46 46l-3-3M30 6v4M30 50v4M6 30h4M50 30h4" },
  bat: {
    solid: `M28 6h4v13h3a2 2 0 0 1 2 2v21q0 5-7 5t-7-5V21a2 2 0 0 1 2-2h3z${ball(47, 30, 5)}`,
    cut: "M30 22v20M28 10h4M28 14h4",
    turn: 32,
  },
  crown: {
    solid: `M13 38L9 17l11 9 10-15 10 15 11-9-4 21zM13 41h34v5H13z${ball(30, 9, 2.6)}${ball(8, 15, 2.4)}${ball(52, 15, 2.4)}`,
    cut: "M20 43.500h.1M30 43.500h.1M40 43.500h.1",
  },
  stumps: {
    solid:
      "M17 18h5v30h-5zM27.5 18h5v30h-5zM38 18h5v30h-5zM15 13l12-5 1.5 3.5-12 5zM33 9l12 2-.6 3.6-12-2z",
  },
  seam: {
    solid: ball(30, 27, 15),
    cut: "M27 12.5v29M33 12.5v29M29.3 16h1.4M29.3 21h1.4M29.3 26h1.4M29.3 31h1.4M29.3 36h1.4",
  },
  peaks: {
    solid: "M6 44L23 20l8 11 5-7 18 20zM23 20V7l10 4.5-10 4.500z",
    cut: "M18.5 27l4 3 4-4M33 28l3 2 3-2",
  },
  bolt: { solid: "M34 5L15 31h11l-4 17 22-26H32z" },
  cupped: {
    solid: `M9 26c0 13 9 21 21 21s21-8 21-21l-6 2c-1 8-7 11-15 11s-14-3-15-11z${ball(30, 21, 9)}`,
    cut: "M26 14q5 7 0 14",
  },
  glove: {
    solid:
      "M19 47V34l-8-9q-1-4 3-4l7 6V12q0-3 2.5-3T26 12v12h1V8q0-3 2.5-3T32 8v16h1V10q0-3 2.5-3T38 10v15h1v-8q0-3 2.5-3t2.5 3v17q0 8-5 13z",
    cut: "M21 42h20",
  },
  target: {
    stroke: "M30 11a18 18 0 1 0 17 12M30 20a9 9 0 1 0 9 9M30 29L51 8M44 8h7v7",
    solid: ball(30, 29, 3),
  },
  net: {
    stroke: "M9 44V14h42v30",
    fine: "M17 14v28M25 14v28M35 14v28M43 14v28M9 22h42M9 31h42",
    solid: ball(30, 35, 9),
    cut: "M30 30l4.5 3.3-1.7 5.400h-5.600l-1.7-5.400z",
  },
  hat: {
    solid: "M17 9q13 4 26 0l-3 27H20zM8 36q22 9 44 0l1 5q-23 11-46 0z",
    cut: "M19.5 29q10.5 4 21 0",
  },
  lock: {
    solid: "M14 25h32v22q-16 5-32 0z",
    stroke: "M20 25v-6a10 10 0 0 1 20 0v6",
    cut: "M30 32v7",
  },
  comet: {
    solid: ball(39, 19, 11),
    stroke: "M29 28L10 45M25 19L9 30M39 34L27 46",
    cut: "M39 13l5.5 4-2 6.500h-7l-2-6.500z",
  },
  hoop: {
    stroke: "M12 26h36",
    fine: "M15 27l6 19M45 27l-6 19M25 27l2 19M35 27l-2 19M18 36h24M21 44h18",
    solid: ball(30, 14, 10),
    cut: "M20 14h20M30 4v20",
  },
  spring: { solid: "M10 28L30 9l20 19v8L30 18 10 36zM10 42l20-18 20 18v7L30 32 10 49z" },
  linked: { stroke: "M33 20a12 12 0 1 0 0 18M27 20a12 12 0 1 1 0 18" },
  volley: {
    solid: ball(30, 27, 17),
    cut: "M30 10q-5 16 13 28M29 11q15 6 17 19M14 23q14-7 31 5M18 39q4-14 15-20",
  },
  spade: {
    solid:
      "M30 6C22 19 11 23 11 32a8.5 8.5 0 0 0 16 4q0 7-5 11h16q-5-4-5-11a8.5 8.5 0 0 0 16-4c0-9-11-13-19-26z",
  },
  wall: {
    solid:
      "M10 13h18v9H10zM31 13h19v9H31zM10 25h9v9h-9zM22 25h16v9H22zM41 25h9v9h-9zM10 37h18v9H10zM31 37h19v9H31z",
  },
  cup: {
    solid: "M18 7h24v14a12 12 0 0 1-24 0zM27 32h6v7h-6zM19 40h22v7H19z",
    stroke: "M18 11H9q0 12 11 14M42 11h9q0 12-11 14",
    cut: "M24 12v9",
  },
  ribbon: { solid: ball(30, 24, 13), stroke: "M22 34l-4 14M38 34l4 14", cut: "M30 18v12" },
} satisfies Record<string, Art>;

type Look = {
  form: keyof typeof forms;
  metal: keyof typeof metals;
  enamel: keyof typeof enamels;
  art: keyof typeof art;
  figure?: string;
  large?: boolean;
};

const looks: Record<string, Look> = {
  matches_1: { form: "arch", metal: "bronze", enamel: "ember", art: "sunrise" },
  matches_10: {
    form: "decagon",
    metal: "silver",
    enamel: "sky",
    art: "studs",
    figure: "10",
    large: true,
  },
  matches_50: {
    form: "seal",
    metal: "gold",
    enamel: "plum",
    art: "wreath",
    figure: "50",
    large: true,
  },
  fifty: { form: "shield", metal: "silver", enamel: "pine", art: "bat", figure: "50" },
  hundred: { form: "sun", metal: "gold", enamel: "blood", art: "crown", figure: "100" },
  three_wickets: { form: "kite", metal: "bronze", enamel: "night", art: "stumps", figure: "3" },
  five_wickets: { form: "star", metal: "gold", enamel: "blood", art: "seam", figure: "5" },
  runs_500: { form: "hexagon", metal: "gold", enamel: "teal", art: "peaks", figure: "500" },
  wickets_25: { form: "diamond", metal: "black", enamel: "sun", art: "bolt", figure: "25" },
  catches_5: { form: "flower", metal: "bronze", enamel: "leaf", art: "cupped", figure: "5" },
  catches_25: { form: "spark", metal: "gold", enamel: "pine", art: "glove", figure: "25" },
  run_outs_3: { form: "octagon", metal: "silver", enamel: "rust", art: "target", figure: "3" },
  goal: { form: "pentagon", metal: "bronze", enamel: "leaf", art: "net" },
  hat_trick: { form: "petals", metal: "gold", enamel: "night", art: "hat", figure: "3" },
  clean_sheet: { form: "shield", metal: "silver", enamel: "ice", art: "lock" },
  goals_25: { form: "sun", metal: "black", enamel: "ember", art: "comet", figure: "25" },
  points_20: { form: "coin", metal: "bronze", enamel: "rust", art: "hoop", figure: "20" },
  rebounds_10: { form: "hexagon", metal: "silver", enamel: "violet", art: "spring", figure: "10" },
  double_double: { form: "diamond", metal: "gold", enamel: "rose", art: "linked", figure: "2x" },
  points_15: { form: "flower", metal: "silver", enamel: "teal", art: "volley", figure: "15" },
  aces_5: { form: "kite", metal: "gold", enamel: "night", art: "spade", figure: "5" },
  blocks_5: { form: "arch", metal: "silver", enamel: "plum", art: "wall", figure: "5" },
  champions: { form: "sun", metal: "gold", enamel: "violet", art: "cup" },
};

const other: Look = { form: "coin", metal: "silver", enamel: "night", art: "ribbon" };

function Relief({ of, fill, cut }: { of: Art; fill: string; cut: string }) {
  const shared = { strokeLinecap: "round", strokeLinejoin: "round" } as const;
  const layer = (paint: string) => (
    <>
      {of.fine && <path d={of.fine} fill="none" stroke={paint} strokeWidth="1.4" {...shared} />}
      {of.stroke && <path d={of.stroke} fill="none" stroke={paint} strokeWidth="4" {...shared} />}
      {of.solid && <path d={of.solid} fill={paint} stroke={paint} strokeWidth="1" {...shared} />}
    </>
  );
  return (
    <g transform={of.turn ? `rotate(${of.turn} 30 27)` : undefined}>
      <g transform="translate(0 2.2)" opacity=".5">
        {layer(cut)}
      </g>
      <g transform="translate(0 -.8)">{layer("#fff")}</g>
      {layer(fill)}
      {of.cut && <path d={of.cut} fill="none" stroke={cut} strokeWidth="1.8" {...shared} />}
    </g>
  );
}

export function Medal({ kind }: { kind: string }) {
  const id = useId();
  const look = looks[kind] ?? other;
  const [light, main, dark, bright] = metals[look.metal];
  const [glow, deep] = enamels[look.enamel];
  const form = forms[look.form];
  const use = (name: string) => `url(#${id}${name})`;
  const inset = (size: number) => `translate(60 60) scale(${size}) translate(-60 -60)`;
  return (
    <span className="m">
      <svg viewBox="0 0 120 128" aria-hidden="true">
        <defs>
          <linearGradient id={`${id}rim`} x1=".1" y1="0" x2=".85" y2="1">
            <stop stopColor={light} />
            <stop offset=".3" stopColor={main} />
            <stop offset=".5" stopColor={bright} />
            <stop offset=".72" stopColor={main} />
            <stop offset="1" stopColor={dark} />
          </linearGradient>
          <linearGradient id={`${id}lip`} x1="0" y1="0" x2="0" y2="1">
            <stop stopColor={dark} />
            <stop offset="1" stopColor={light} />
          </linearGradient>
          <linearGradient id={`${id}art`} x1="0" y1="0" x2=".4" y2="1">
            <stop stopColor={light} />
            <stop offset=".6" stopColor={bright} />
            <stop offset="1" stopColor={main} />
          </linearGradient>
          <radialGradient id={`${id}field`} cx=".5" cy=".3" r=".8">
            <stop stopColor={glow} />
            <stop offset="1" stopColor={deep} />
          </radialGradient>
          <linearGradient id={`${id}gloss`} x1="0" y1="0" x2="0" y2="1">
            <stop stopColor="#fff" stopOpacity=".5" />
            <stop offset="1" stopColor="#fff" stopOpacity="0" />
          </linearGradient>
          <clipPath id={`${id}inside`}>
            <path d={form} transform={inset(0.8)} />
          </clipPath>
        </defs>
        <ellipse className="ground" cx="60" cy="121" rx="36" ry="5" />
        <path d={form} transform="translate(0 6)" fill={dark} />
        <path d={form} transform="translate(0 3)" fill={dark} stroke={main} strokeWidth=".6" />
        <path d={form} fill={use("rim")} stroke={light} strokeWidth="1" strokeLinejoin="round" />
        <path
          d={form}
          transform={inset(0.9)}
          fill="none"
          stroke={dark}
          strokeOpacity=".45"
          strokeWidth="1.5"
          strokeDasharray=".1 4.2"
          strokeLinecap="round"
        />
        <path d={form} transform={inset(0.83)} fill={use("lip")} />
        <path d={form} transform={inset(0.79)} fill={use("field")} />
        <g clipPath={use("inside")}>
          <g stroke="#fff" strokeOpacity=".1" strokeWidth="5">
            {Array.from({ length: 12 }, (_, i) => i * 30).map((turn) => (
              <path key={turn} d="M60 52V0" transform={`rotate(${turn} 60 52)`} />
            ))}
          </g>
        </g>
        <g transform={look.large ? "translate(26 26) scale(1.13)" : "translate(28 24) scale(1.06)"}>
          <Relief of={art[look.art]} fill={use("art")} cut={deep} />
        </g>
        {look.figure && look.large && (
          <g className="figure" fontSize="31">
            <text x="60" y="73" fill={deep}>
              {look.figure}
            </text>
            <text x="60" y="71" fill={use("art")}>
              {look.figure}
            </text>
          </g>
        )}
        {look.figure && !look.large && (
          <g className="figure" fontSize="17">
            <path d="M22 86l-10 4 5 9-5 9h16zM98 86l10 4-5 9 5 9H92z" fill={dark} />
            <path d="M22 84q38 9 76 0v18q-38 9-76 0z" fill={dark} transform="translate(0 2.5)" />
            <path
              d="M22 84q38 9 76 0v18q-38 9-76 0z"
              fill={use("rim")}
              stroke={light}
              strokeWidth=".8"
            />
            <text x="60" y="103" fill={look.metal === "black" ? light : deep}>
              {look.figure}
            </text>
          </g>
        )}
        <g clipPath={use("inside")}>
          <ellipse cx="48" cy="22" rx="52" ry="30" fill={use("gloss")} />
        </g>
      </svg>
    </span>
  );
}
