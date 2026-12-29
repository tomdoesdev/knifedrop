import { editFrom } from "./focus.js";

// make builds an element. Text always goes in as text, never as HTML.
export function make(tag, props = {}, ...children) {
  const el = document.createElement(tag);
  for (const [key, value] of Object.entries(props)) {
    if ((key === "onclick" && tag === "button") || (key === "onchange" && tag === "input")) {
      el.addEventListener(key.slice(2), event => {
        // In-flight tests keep their keyboard position with aria-disabled.
        // Unlike native disabled, this also needs an activation guard.
        if (el.getAttribute("aria-disabled") !== "true") editFrom(el, () => value(event));
      });
    } else if (key.startsWith("on")) el.addEventListener(key.slice(2), value);
    else if (value !== undefined && value !== false) el.setAttribute(key, value === true ? "" : value);
  }
  el.append(...children.filter((child) => child !== undefined && child !== null && child !== ""));
  return el;
}
