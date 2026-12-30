// Questions and messages that stop you until you answer. Use these, and
// never confirm() or alert(). The Mac window shows neither: it answers "no"
// to every confirm, so a button that asked first would do nothing.
import { returnTo } from "./focus.js";
import { make } from "./make.js";

let serial = 0;

function show(title, text, ...buttons) {
  const back = returnTo();
  const id = "question-" + ++serial;
  // Save warnings put each part on its own line.
  const lines = text.split("\n").filter(Boolean).map((line) => make("p", {}, line));
  const dialog = make("dialog", { class: "question", "aria-labelledby": id }, make("h2", { id }, title), ...lines,
    make("form", { method: "dialog" }, ...buttons));
  document.body.append(dialog);
  return new Promise((resolve) => {
    // Escape closes it with no value, the same as Cancel.
    dialog.onclose = () => {
      dialog.remove();
      if (back?.isConnected) back.focus({ preventScroll: true });
      resolve(dialog.returnValue === "yes");
    };
    dialog.showModal();
  });
}

// sure asks before doing something you might not want. The answer comes
// later, so wait for it: if (!(await sure(...))) return;
export const sure = (title, text, yes) =>
  show(title, text, make("button", { value: "no", autofocus: true }, "Cancel"), make("button", { value: "yes", class: "main" }, yes));

// tell says something you have to see. Nothing needs to wait for it.
export const tell = (text, title = "Something to check") =>
  show(title, text, make("button", { value: "yes", class: "main", autofocus: true }, "OK"));
