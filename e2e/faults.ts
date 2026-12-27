export type Fault = { rule: string; text: string; detail: string };

export function faults(large: boolean): Fault[] {
  const found: Fault[] = [];
  const seen = new Set<string>();
  const note = (rule: string, node: Element, detail = "") => {
    const text = (node.textContent ?? "").trim().slice(0, 40) || node.outerHTML.slice(0, 100);
    const key = `${rule}/${node.className}/${detail}`;
    if (!seen.has(key)) found.push({ rule, text, detail: `${detail} ${node.className}`.trim() });
    seen.add(key);
  };
  const shown = (node: Element) =>
    node.checkVisibility({ opacityProperty: true, visibilityProperty: true }) &&
    !node.closest("[aria-hidden=true], [inert]");

  if (document.documentElement.scrollWidth > Math.min(innerWidth, screen.width))
    note("sideways scroll", document.body, `${document.documentElement.scrollWidth}`);

  if (large) {
    for (const node of document.querySelectorAll("button, a, h1:not(.sr-only), h2, label"))
      if (shown(node) && node.scrollWidth > node.clientWidth + 2 && node.clientWidth > 0) {
        const style = getComputedStyle(node);
        if (style.overflowX !== "visible" && style.textOverflow !== "ellipsis")
          note("cut off", node);
      }
    const lines: { node: Element; box: DOMRect }[] = [];
    const texts = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
    const range = document.createRange();
    while (texts.nextNode()) {
      const node = texts.currentNode.parentElement;
      if (!node || !texts.currentNode.textContent?.trim() || !shown(node)) continue;
      if (node.closest(".sr-only, .hz-reel, svg")) continue;
      range.selectNodeContents(texts.currentNode);
      let [left, right] = [0, innerWidth];
      for (let up: Element | null = node; up; up = up.parentElement) {
        if (getComputedStyle(up).overflowX === "visible") continue;
        const clip = up.getBoundingClientRect();
        [left, right] = [Math.max(left, clip.left), Math.min(right, clip.right)];
      }
      for (const box of range.getClientRects()) {
        const from = Math.max(left, box.left);
        const to = Math.min(right, box.right);
        if (to > from) lines.push({ node, box: new DOMRect(from, box.top, to - from, box.height) });
      }
    }
    for (const [i, a] of lines.entries())
      for (const b of lines.slice(i + 1)) {
        const wide = Math.min(a.box.right, b.box.right) - Math.max(a.box.left, b.box.left);
        const tall = Math.min(a.box.bottom, b.box.bottom) - Math.max(a.box.top, b.box.top);
        const least = Math.min(a.box.height, b.box.height) / 2;
        const layered = Boolean(a.node.closest(".hz-dock")) !== Boolean(b.node.closest(".hz-dock"));
        if (!layered && a.node !== b.node && wide > 4 && tall > least)
          note("on top of", a.node, (b.node.textContent ?? "").slice(0, 30));
      }
    return found;
  }

  const nameOf = (node: Element) => {
    const by = node.getAttribute("aria-labelledby");
    const label = (node as HTMLInputElement).labels?.[0]?.textContent;
    const image = node.querySelector("img[alt], svg[aria-label], [role=img][aria-label]");
    return (
      node.getAttribute("aria-label") ||
      (by && document.getElementById(by)?.textContent) ||
      label ||
      node.textContent ||
      image?.getAttribute("alt") ||
      image?.getAttribute("aria-label") ||
      ""
    ).trim();
  };
  const controls = "button, a[href], input, select, textarea, [role=button], [role=dialog]";
  for (const node of document.querySelectorAll(controls))
    if (shown(node) && !nameOf(node)) note("no name", node);
  for (const image of document.querySelectorAll("img:not([alt])")) note("no alt text", image);
  const ids = [...document.querySelectorAll("[id]")].map((node) => node.id);
  for (const id of ids.filter((x, i) => ids.indexOf(x) !== i))
    note("repeated id", document.getElementById(id) as Element, id);
  if (document.querySelectorAll("h1").length !== 1)
    note("needs one h1", document.body, `${document.querySelectorAll("h1").length}`);
  if (!document.querySelector("main")) note("no main", document.body);

  const pen = document.createElement("canvas").getContext("2d", { willReadFrequently: true });
  if (!pen) return found;
  type Color = [number, number, number, number];
  const parse = (value: string): Color => {
    pen.clearRect(0, 0, 1, 1);
    pen.fillStyle = value;
    pen.fillRect(0, 0, 1, 1);
    const [r = 0, g = 0, b = 0, a = 0] = pen.getImageData(0, 0, 1, 1).data;
    return [r, g, b, a / 255];
  };
  const over = (top: Color, under: Color): Color => {
    const mix = (i: 0 | 1 | 2) => top[i] * top[3] + under[i] * (1 - top[3]);
    return [mix(0), mix(1), mix(2), 1];
  };
  const light = (color: Color) => {
    const [r = 0, g = 0, b = 0] = color.slice(0, 3).map((part) => {
      const c = part / 255;
      return c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
    });
    return 0.2126 * r + 0.7152 * g + 0.0722 * b;
  };
  const paperOf = (start: Element): Color | undefined => {
    const layers: Color[] = [];
    for (let node: Element | null = start; node; node = node.parentElement) {
      const style = getComputedStyle(node);
      if (style.backgroundImage !== "none") return undefined;
      const color = parse(style.backgroundColor);
      if (color[3] > 0) layers.push(color);
      if (color[3] === 1) break;
    }
    return layers.reduceRight<Color>((under, top) => over(top, under), [255, 255, 255, 1]);
  };
  const words = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
  while (words.nextNode()) {
    const node = words.currentNode.parentElement;
    if (!node || !words.currentNode.textContent?.trim() || !shown(node)) continue;
    if (node.closest(":disabled, [aria-disabled=true], script, style, svg")) continue;
    const paper = paperOf(node);
    if (!paper) continue;
    const style = getComputedStyle(node);
    const [a, b] = [light(over(parse(style.color), paper)), light(paper)];
    const ratio = (Math.max(a, b) + 0.05) / (Math.min(a, b) + 0.05);
    const size = Number.parseFloat(style.fontSize);
    const big = size >= 24 || (size >= 18.66 && Number(style.fontWeight) >= 700);
    if (ratio < (big ? 3 : 4.5)) note("contrast", node, ratio.toFixed(2));
  }
  return found;
}
