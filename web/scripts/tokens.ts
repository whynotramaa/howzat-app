const root = new URL("../../", import.meta.url);
const tokens = await Bun.file(new URL("design/tokens.json", root)).json();

type Named = { name: string; value: string };
type Themed = { name: string; value: { dark: string; light: string } };
type Style = {
  name: string;
  fontSize: string;
  lineHeight: string;
  fontWeight: string | number;
  letterSpacing: string;
};
type Group = { family: string; styles: Style[] };
type Font = { family: string; file: string; weight: string; style: string; unicodeRange: string };

const line = ({ name, value }: Named) => `  --${name}: ${value};`;
const themed = (theme: "dark" | "light") =>
  [...(tokens.color.tokens as Themed[]), ...(tokens.shadow.tokens as Themed[])]
    .map(({ name, value }) => line({ name, value: value[theme] }))
    .join("\n");

const fonts = (tokens.type.fonts as Font[]).map(
  (f) => `@font-face {
  font-family: "${f.family}";
  src: url("../../../design/${f.file}") format("woff2");
  font-weight: ${f.weight};
  font-style: ${f.style};
  font-display: swap;
  unicode-range: ${f.unicodeRange};
}`,
);

const constants: Named[] = [
  ...Object.entries(tokens.type.families as Record<string, string>).map(([name, value]) => ({
    name: `font-${name}`,
    value,
  })),
  ...tokens.radius.tokens,
  ...tokens.easing.tokens,
];

const plain: Named[] = [
  ...tokens.spacing.tokens,
  ...tokens.duration.tokens,
  ...tokens.opacity.tokens,
];

const styles = (tokens.type.groups as Group[]).flatMap(({ family, styles }) =>
  styles.map(
    (s) => `@utility type-${s.name} {
  font-family: var(--font-${family});
  font-size: ${s.fontSize};
  line-height: ${s.lineHeight};
  font-weight: ${s.fontWeight};
  letter-spacing: ${s.letterSpacing};${family === "sans" ? "" : "\n  font-variant-numeric: tabular-nums;"}
}`,
  ),
);

const css = `${fonts.join("\n")}

@theme static {
  --*: initial;
  --spacing: 4px;
  --breakpoint-md: 720px;
  --breakpoint-lg: 1024px;
${constants.map(line).join("\n")}
}

@theme inline {
${(tokens.color.tokens as Themed[]).map(({ name }) => `  --color-${name}: var(--${name});`).join("\n")}
}

:root {
${plain.map(line).join("\n")}
}

:root,
[data-theme="light"] {
  color-scheme: light;
${themed("light")}
}

[data-theme="dark"] {
  color-scheme: dark;
${themed("dark")}
}

${styles.join("\n\n")}
`;

await Bun.write(new URL("web/src/styles/tokens.css", root), css);
