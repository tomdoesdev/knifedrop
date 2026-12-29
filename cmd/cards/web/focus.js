// Safari does not focus a clicked button. During a synchronous editor
// update the clicked control is the one to return to in either browser.
// Forget the event immediately so later validation follows the user's focus.
let editing;
export function editFrom(control, update) {
  const previous = editing;
  editing = control;
  try {
    return update();
  } finally {
    editing = previous;
  }
}

// Where to go back to after a question. Ask before opening it.
export const returnTo = () => editing ?? document.activeElement;

// Limit scrolling to the requested viewport. scrollIntoView on a popover
// option can also scroll the editor behind the list in WebKit.
export function reveal(port, control, region = control) {
  if (!port?.clientHeight || !control?.getClientRects().length) return;
  const top = port.getBoundingClientRect().top + port.clientTop;
  const bottom = top + port.clientHeight;
  const box = region.getBoundingClientRect();
  const target = box.height <= port.clientHeight ? box : control.getBoundingClientRect();
  if (target.top < top) port.scrollTop -= Math.ceil(top - target.top);
  else if (target.bottom > bottom) port.scrollTop += Math.ceil(target.bottom - bottom);
}

// A whole new row is useful context when it fits. On small screens only
// the edited control has to be visible. Never move the adjacent panel.
export function focusField(field, region = field) {
  if (!field?.isConnected) return;
  field.focus({ preventScroll: true });
  reveal(field.closest("#form, #result"), field, region);
}

// On insert and delete, the invoking button moves or disappears. Start
// at the affected row, then fall back to its neighbour or the list adder.
export function changeRows(change, selector, index, field, fallback) {
  const form = document.getElementById("form");
  const top = form.scrollTop;
  // Suppress automatic focus on the old Add/Remove button. Its index
  // may now refer to a different item.
  editFrom(form, change);
  const rows = form.querySelectorAll(selector);
  const row = rows[Math.min(index, rows.length - 1)];
  form.scrollTop = top;
  const target = row?.querySelector(field);
  if (target) focusField(target, row);
  else focusField(form.querySelector(fallback));
}

// Each repeated row has its own scope. Picker IDs are generated on every
// draw, and their selected text can change, so identify them by field.
function key(control) {
  const scope =
    control.closest("[data-row]")?.dataset.row ?? control.closest(".form-section")?.getAttribute("aria-label") ?? "";
  const name =
    control.dataset.field ||
    control.dataset.price ||
    control.id ||
    control.getAttribute("aria-label") ||
    control.labels?.[0]?.textContent ||
    control.textContent;
  return JSON.stringify([scope, control.tagName, name]);
}

const fields = "button, input, textarea, select, summary";
function available(el) {
  return !el.disabled && !el.closest("[popover]") && el.getClientRects().length;
}

// A selection belongs to a particular revision of the text. Never apply
// offsets from an earlier draft after a save, undo or generated rewrite.
export function selectionOf(control) {
  if (control?.selectionStart == null) return;
  return {
    key: key(control),
    value: control.value,
    start: control.selectionStart,
    end: control.selectionEnd,
    direction: control.selectionDirection,
    scroll: control.scrollTop,
  };
}

export function restoreSelection(root, saved) {
  if (!saved) return;
  const field = [...root.querySelectorAll("textarea, input")].find((el) => key(el) === saved.key);
  if (field?.value !== saved.value || field.selectionStart == null) return;
  field.setSelectionRange(saved.start, saved.end, saved.direction);
  field.scrollTop = saved.scroll;
}

// Replacing a test panel during a search would close the native popover
// and discard the query. Coalesce updates and read the current model on
// dismissal. Navigation or a selection may already have retired the panel.
const pending = new WeakSet();
export function waitForPicker(root, refresh) {
  const panel = root.querySelector(".picker :popover-open");
  if (!panel) return false;
  if (!pending.has(panel)) {
    pending.add(panel);
    panel.addEventListener(
      "toggle",
      () => {
        pending.delete(panel);
        if (root.contains(panel)) refresh();
      },
      { once: true },
    );
  }
  return true;
}

// replaceChildren temporarily empties the scroll container. WKWebView
// clamps its offset to zero at that point, even for a like-for-like edit.
// Restore synchronously, before paint, and only for this mounted pane.
export function repaint(root, ...children) {
  const panel = root.closest("#form, #result") ?? root;
  const top = panel.scrollTop,
    left = panel.scrollLeft;
  const from = editing ?? document.activeElement;
  const ownsFocus = root !== from && root.contains(from) && !from.closest("[data-refocus]");
  const caret = ownsFocus && selectionOf(from);
  const name = ownsFocus && key(from);
  const open = [...root.querySelectorAll("details.scale[id], details#card-sample")].map((el) => [el.id, el.open]);
  root.replaceChildren(...children);
  for (const [id, expanded] of open) {
    const detail = document.getElementById(id);
    if (detail && root.contains(detail)) detail.open = expanded;
  }
  panel.scrollTop = top;
  panel.scrollLeft = left;
  if (!ownsFocus) return;
  const controls = [...root.querySelectorAll(fields)];
  let next = controls.find((el) => key(el) === name && available(el));
  // A trial move can be spent and the look's Save and Undo buttons
  // disappear on success. Stay within that tool, next to its actions.
  if (!next && root.id === "trial-result") next = controls.find(available);
  if (!next && root.classList.contains("look")) next = controls.findLast(available);
  if (next !== document.activeElement) next?.focus({ preventScroll: true });
  restoreSelection(root, caret);
  // A delayed preview can replace an offscreen control after the author
  // has scrolled elsewhere. Only direct edits request a reveal.
  if (editing && next) reveal(panel, next);
}
