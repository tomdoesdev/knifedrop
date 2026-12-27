// A map of what a keystone leads to, with a column for each step.
import { make } from "./make.js";

// stepsOf is the majors you could choose at each step.
export function stepsOf({ majors, paths }) {
  const after = (list) => [...new Set(list.flatMap((id) => paths[id] ?? []))];
  const second = after(majors);
  return [majors, second, after(second)];
}

const SVG = "http://www.w3.org/2000/svg";

// mapOf is given how to make a button for each talent.
export function mapOf(key, node) {
  const steps = stepsOf(key);
  const nodes = steps.map((step) => new Map(step.map((id) => [id, node(id)])));
  const lines = document.createElementNS(SVG, "svg");
  lines.setAttribute("aria-hidden", "true");
  const column = (title, buttons) => make("div", { class: "step" }, make("p", { class: "quiet small" }, title), make("div", {}, ...buttons));
  const map = make("div", { class: "map" }, lines, ...nodes.map((step, i) => column(["First major", "Second major", "Third major"][i], step.values())));

  // Buttons only have a place once they're on the page, and it changes with the window's size.
  function draw() {
    const { left, top } = map.getBoundingClientRect();
    const line = (from, to) => {
      const [a, b] = [from.getBoundingClientRect(), to.getBoundingClientRect()];
      const [x1, y1, x2, y2] = [a.right - left + map.scrollLeft, a.top + a.height / 2 - top, b.left - left + map.scrollLeft, b.top + b.height / 2 - top];
      const curve = document.createElementNS(SVG, "path");
      curve.setAttribute("d", `M${x1} ${y1}C${(x1 + x2) / 2} ${y1} ${(x1 + x2) / 2} ${y2} ${x2} ${y2}`);
      if ([from, to].some((el) => el.hasAttribute("aria-current"))) curve.setAttribute("class", "on");
      return curve;
    };
    lines.replaceChildren(...nodes.slice(0, 2).flatMap((step, i) => [...step].flatMap(([id, from]) =>
      (key.paths[id] ?? []).filter((to) => nodes[i + 1].has(to)).map((to) => line(from, nodes[i + 1].get(to))))));
  }
  new ResizeObserver(draw).observe(map);
  return map;
}
