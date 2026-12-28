import { make } from "./make.js";

// Group fields by the decision they control. Keep the heading in the
// reading order so keyboard and screen reader users can skim long forms.
export function formSection(title, ...children) {
  return make("section", { class: "form-section", "aria-label": title }, make("h3", {}, title), ...children);
}

// An unsaved marker must not resize a tab and move its neighbours while
// typing. Keep the button name stable and expose the state separately.
export function markDraft(view, changed) {
  const tab = document.getElementById(view + "-tab");
  if (changed) {
    tab.title = "Unsaved changes";
    tab.setAttribute("aria-description", tab.title);
  } else {
    tab.removeAttribute("title");
    tab.removeAttribute("aria-description");
  }
}

// Each tab owns the footer only while it's visible. Keep it outside both
// scrolling panels, including when the preview grows taller than the form.
export function actionBar(label = "", ...actions) {
  const bar = document.getElementById("actions");
  bar.hidden = !label;
  bar.replaceChildren(make("span", { class: "quiet small", role: "status" }, label), ...actions);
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
