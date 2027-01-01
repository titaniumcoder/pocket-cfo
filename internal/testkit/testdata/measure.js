// Measures what is really on the page: the contrast of every text, of the edge of every control
// and, with ring set, of the ring that shows the keyboard position. Whatever cannot be measured
// is a problem too.
(ring) => {
  const problems = [];
  let texts = 0, edges = 0, rings = 0;

  const parse = (colour) => {
    const m = colour.match(/^rgba?\((\d+), (\d+), (\d+)(?:, ([\d.]+))?\)$/);
    return m && { rgb: [+m[1], +m[2], +m[3]], alpha: m[4] === undefined ? 1 : +m[4] };
  };
  const luminance = ({ rgb }) => {
    const [r, g, b] = rgb.map((v) => {
      v /= 255;
      return v <= 0.04045 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4;
    });
    return 0.2126 * r + 0.7152 * g + 0.0722 * b;
  };
  const contrast = (a, b) => {
    const [x, y] = [luminance(a), luminance(b)];
    return (Math.max(x, y) + 0.05) / (Math.min(x, y) + 0.05);
  };
  // The colour that fills an element, or null if it cannot be told for sure.
  const fill = (element) => {
    let found = null;
    for (let e = element; e; e = e.parentElement) {
      const style = getComputedStyle(e);
      if (style.opacity !== "1" || style.filter !== "none" || style.mixBlendMode !== "normal") return null;
      if (found) continue;
      if (style.backgroundImage !== "none") return null;
      const colour = parse(style.backgroundColor);
      if (!colour || (colour.alpha > 0 && colour.alpha < 1)) return null;
      if (colour.alpha === 1) found = colour;
    }
    return found;
  };
  const name = (e) => {
    const mode = e.closest(".mode");
    return `${mode ? mode.className + ": " : ""}<${e.tagName.toLowerCase()} class="${e.className}"> "${e.textContent.trim().slice(0, 30)}"`;
  };
  const check = (what, e, colour, behind, needed) => {
    if (!colour || colour.alpha !== 1 || !behind) {
      problems.push(`${what} cannot be measured: ${name(e)}`);
      return;
    }
    const value = contrast(colour, behind);
    if (value < needed) problems.push(`${what} has ${value.toFixed(2)}:1, needs ${needed}:1: ${name(e)}`);
  };

  const checkText = (e, style, behind) => {
    const size = parseFloat(style.fontSize);
    const large = size >= 24 || (size >= 18.66 && +style.fontWeight >= 700);
    check("text", e, parse(style.color), behind, large ? 3 : 4.5);
    texts++;
  };
  const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
  const seen = new Set();
  while (walker.nextNode()) {
    const e = walker.currentNode.parentElement;
    if (!walker.currentNode.data.trim() || seen.has(e) || !e.checkVisibility()) continue;
    seen.add(e);
    checkText(e, getComputedStyle(e), fill(e));
  }
  // Text that comes from the stylesheet, such as the mark in front of an error.
  for (const e of [document.body, ...document.body.querySelectorAll("*")]) {
    if (!e.checkVisibility()) continue;
    for (const part of ["::before", "::after"]) {
      const style = getComputedStyle(e, part);
      if (["none", "normal", '""'].includes(style.content) || style.display === "none") continue;
      const own = parse(style.backgroundColor);
      const clear = style.opacity === "1" && style.filter === "none" && style.mixBlendMode === "normal" && style.backgroundImage === "none";
      const around = fill(e);
      checkText(e, style, !clear || !around || !own ? null : own.alpha === 0 ? around : own.alpha === 1 ? own : null);
    }
  }

  // What is typed into a field is no text node, so the walker above does not see it.
  for (const e of document.querySelectorAll("input, select, textarea")) {
    checkText(e, getComputedStyle(e), fill(e));
    if (e.placeholder) problems.push(`placeholder is not measured: ${name(e)}`);
  }

  for (const e of document.querySelectorAll("button, input, select, textarea")) {
    const style = getComputedStyle(e);
    const outside = fill(e.parentElement);
    const border = parse(style.borderTopColor);
    const inside = fill(e);
    const visible = parseFloat(style.borderTopWidth) > 0 && border && border.alpha > 0;
    const icon = e.querySelector("svg");
    // A button that is only a sign, without a border and without a fill that stands out, is seen by
    // its sign. A filled button is seen by its fill, the others by their border.
    if (!visible && icon?.checkVisibility() && !e.innerText.trim() && inside && outside && contrast(inside, outside) < 3) {
      check("sign", e, parse(getComputedStyle(icon).color), inside, 3);
    } else {
      check("edge", e, visible ? border : inside, outside, 3);
    }
    edges++;
  }

  if (ring) {
    for (const e of document.querySelectorAll("a[href], button:enabled, input:enabled, select:enabled, textarea:enabled")) {
      const style = getComputedStyle(e);
      if (style.outlineStyle === "none" || parseFloat(style.outlineWidth) < 2) {
        problems.push(`no keyboard ring: ${name(e)}`);
        continue;
      }
      check("keyboard ring", e, parse(style.outlineColor), fill(e.parentElement), 3);
      rings++;
    }
  }
  return { problems, texts, edges, rings };
}
