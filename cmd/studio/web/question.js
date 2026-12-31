// Questions that stop you until you answer. Use these, and never confirm()
// or alert(). The Mac window shows neither: it answers "no" to every confirm,
// so a button that asked first would do nothing.
import { make } from "./make.js";

let serial = 0;

// sure asks before doing something you might not want. The answer comes
// later, so wait for it: if (!(await sure(...))) return;
export function sure(title, text, yes) {
  const back = document.activeElement;
  const id = "question-" + ++serial;
  const dialog = make("dialog", { class: "question", "aria-labelledby": id }, make("h2", { id }, title), make("p", {}, text),
    make("form", { method: "dialog" }, make("button", { value: "no", autofocus: true }, "Cancel"),
      make("button", { value: "yes", class: "main" }, yes)));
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
