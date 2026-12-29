import { repaint } from "./focus.js";
import { make } from "./make.js";

// Group fields by the decision they control. Keep the heading in the
// reading order so keyboard and screen reader users can skim long forms.
export function formSection(title, ...children) {
  return make("section", { class: "form-section", "aria-label": title }, make("h3", {}, title), ...children);
}

// Only the mounted document owns the toolbar. Keep it outside both
// scrolling panels, including when the preview grows taller than the form.
export function actionBar(label = "", ...actions) {
  const bar = document.getElementById("actions");
  bar.hidden = !label;
  bar.dispatchEvent(new Event("document-change"));
  repaint(bar, make("span", { class: "quiet small", role: "status" }, label), ...actions);
}

// Coalesce typing in the same draft, but run discrete choices immediately.
// The revision check also covers requests already on their way to the server.
export function previewQueue() {
  let timer, revision = 0;
  function cancel() {
    clearTimeout(timer);
    revision++;
  }
  function run(task, typing = false) {
    cancel();
    const token = revision;
    const start = () => task(() => token === revision);
    if (typing) timer = setTimeout(start, 200);
    else start();
  }
  return { run, cancel };
}
