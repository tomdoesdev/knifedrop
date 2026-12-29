import { make } from "./make.js";
import { sure, tell } from "./question.js";

const $ = name => document.getElementById("lua-" + name);
const roots = [["Game", "assets/content/"], ["Debug", "scenarios/content/"]];
const pathOf = file => file.replace(/^(assets|scenarios)\/content\//, "");
const lineCount = text => text.split(/\r\n?|\n/).length;

// Use the exact saved block, never the visual draft. Lua factories have
// no block to find, so use the call site recorded by the sandbox instead.
function locationOf(source, space) {
  const generated = source?.where?.match(/^(.*\.lua):(\d+):$/);
  const file = source?.file || generated?.[1];
  if (!file) return {};
  const root = space === "debug" ? roots[1] : roots[0];
  return { File: root[1] + file, block: source.lua, line: Number(generated?.[2]) };
}

// The parser, Lua runtime and catalog readers spell locations differently.
// Only offer a jump when the diagnostic is for the file being edited.
function problemLine(error, file, text) {
  const name = pathOf(file);
  const detail = error.replace(/^game(?: with debug files)?: /, "");
  if (!detail.startsWith(name)) return;
  const rest = detail.slice(name.length);
  if (rest.startsWith(" at EOF")) return lineCount(text);
  return Number(rest.match(/^(?: line:|:)(\d+)/)?.[1]);
}

// Trim the unchanged ends of the file, keeping duplicate and moved lines
// visible in both versions. A set of lines would lose those edits.
function review(was, now) {
  const [before, after] = [was, now].map(s => s.match(/[^\n]*\n|[^\n]+$/g) ?? []);
  const showEndings = was.replaceAll("\r", "") === now.replaceAll("\r", "");
  let first = 0, tail = 0;
  const limit = Math.min(before.length, after.length);
  while (first < limit && before[first] === after[first]) first++;
  while (first + tail < limit && before.at(-1-tail) === after.at(-1-tail)) tail++;
  function side(title, lines) {
    const changed = lines.slice(first, lines.length-tail);
    const code = changed.map((s, i) => {
      const line = showEndings ? s.replace(/\r?\n$/, end => end === "\n" ? " [LF]\n" : " [CRLF]\n") : s;
      return (i+first+1) + "  " + line;
    }).join("");
    return make("div", {}, make("strong", {}, title), make("pre", {}, changed.length ? code : "—"));
  }
  $("diff").replaceChildren(side("On disk", before), side("Your changes", after));
  $("review").scrollTop = 0;
  $("review").hidden = false;
  $("review").open = true;
}

// One modal owns one file. The underlying tabs keep their own undo and
// recovery state. Only an explicit save can write gameplay content.
export function luaEditor({ask, request, hasDrafts}) {
  const dialog = $("dialog"), menu = $("file"), host = $("code");
  let editor, base, text, busy = false, checked = false, repairing = false;
  const dirty = () => !!base && text !== base.Text;
  const keep = () => dirty() ? {File:base.File, Revision:base.Revision, Was:base.Text, Text:text} : undefined;
  const payload = () => ({File:base.File, Revision:base.Revision, Text:text});

  function message(words, kind = "") {
    const out = $("message");
    out.className = kind;
    out.replaceChildren(words);
    if (kind !== "problem" || !base) return;
    const line = problemLine(words, base.File, text);
    if (line) out.append(" ", make("button", {class:"plain", onclick:()=>editor.jump(line)}, "Go to line " + line));
  }

  function controls() {
    $("dirty").hidden = !dirty();
    $("reset").disabled = !dirty();
    $("save").disabled = !dirty() || !checked;
    $("check").classList.toggle("main", !checked);
    $("save").classList.toggle("main", checked);
  }

  // Freeze only this dialog while a request is in flight. In particular
  // no delayed validation can enable Save for newer, unchecked text.
  async function run(task) {
    if (busy) return;
    busy = true;
    dialog.inert = true;
    try {
      await task();
    } catch (err) {
      if (dialog.open) message(err.message, "problem");
      else await tell(err.message, "Couldn’t open Lua");
    } finally {
      busy = false;
      dialog.inert = false;
    }
  }

  function changed(value, undo, redo) {
    text = value;
    checked = false;
    $("review").hidden = true;
    $("undo").disabled = !undo;
    $("redo").disabled = !redo;
    message(dirty() ? "Validate to review your changes." : "No changes.");
    controls();
  }

  // Source drafts keep their old revision through recovery. Even a valid
  // draft cannot replace another author's edits just because it reopened.
  function show(createEditor, doc, target, draft) {
    editor?.destroy();
    base = draft ? {...doc, Text:draft.Was, Revision:draft.Revision} : doc;
    text = draft?.Text ?? doc.Text;
    menu.replaceChildren();
    for (const [label, root] of roots) {
      const group = make("optgroup", {label});
      for (const file of doc.Files.filter(f => f.startsWith(root))) {
        group.append(make("option", {value:file}, pathOf(file)));
      }
      if (group.childElementCount) menu.append(group);
    }
    menu.value = doc.File;
    const debug = doc.File.startsWith(roots[1][1]);
    $("space").textContent = debug ? "Debug" : "Game";
    $("space").className = debug ? "debug" : "";
    $("notice").hidden = repairing || !hasDrafts();
    $("notice").textContent = "This is the saved file. Form drafts stay separate. Editing the same definition may require a review when you return.";
    // Start with the correct selection before the first keystroke. A
    // deferred jump can otherwise replace a selection the author made.
    dialog.inert = false;
    if (!dialog.open) dialog.showModal();
    const cursor = (line, column) => { $("position").textContent = "Ln " + line + "   Col " + column; };
    editor = createEditor(host, text, {changed, cursor, review: validate});
    changed(text, 0, 0);
    const at = target.block ? text.indexOf(target.block) : -1;
    const line = at >= 0 ? lineCount(text.slice(0, at)) : target.line || 1;
    cursor(line, 1);
    editor.jump(line);
    if (draft && doc.Revision !== draft.Revision) conflict(doc);
    else if (draft) message("Recovered your unsaved Lua. Validate before saving.");
    else if (target.block && at < 0) message("The saved definition changed. Check this file before editing.", "problem");
    else message(debug ? "Scenario content only · scenarios/content" : "Game content · assets/content");
  }

  // Read first. A failed load or a cancelled switch leaves the old buffer
  // and its undo history intact. Reload a changed dependency without
  // discarding edits when the file itself is still byte-for-byte identical.
  function open(target = {}, draft, error) {
    return run(async () => {
      const [{createEditor}, answer] = await Promise.all([
        import("./codemirror.js"), request({do:"open lua", Lua:{File:target.File}}),
      ]);
      if (answer.error && draft) {
        // A deleted file must not take an unsaved recovery copy with it.
        show(createEditor, {File:draft.File, Files:[draft.File]}, target, draft);
        message("The file is unavailable. Copy your recovered edits before closing. " + answer.error, "problem");
        return;
      }
      if (answer.error) throw new Error(answer.error);
      const doc = answer.result;
      if (dirty() && doc.File === base.File && doc.Text === base.Text) {
        base = doc;
        checked = false;
        $("review").hidden = true;
        controls();
        message("The file is unchanged. Your edits are kept. Validate again.");
        return;
      }
      if (dirty() && !await discard()) return;
      show(createEditor, doc, target, draft);
      if (error) message(error, "problem");
    });
  }

  function validate() {
    return run(async () => {
      message("Checking the game and scenario content…");
      const answer = await request({do:"check lua", Lua:payload()});
      checked = !answer.error && dirty();
      controls();
      if (answer.error) return failed(answer);
      if (dirty()) review(base.Text, text);
      message(dirty() ? "Valid. Review the changes before saving." : "Valid. No changes.", "fine");
    });
  }

  // Compare against the actual disk version, never relabel the old
  // baseline as current. Reload still asks before dropping a dirty buffer.
  function conflict(latest) {
    if (latest?.Text !== undefined && latest.Text !== base.Text) {
      review(latest.Text, text);
      message("File changed on disk. Compare below and copy any edits you want to keep before reloading.", "problem");
    } else {
      message("Files changed on disk. Reload the file to check your edits against the latest project.", "problem");
    }
  }

  async function failed(answer) {
    checked = false;
    $("review").hidden = true;
    controls();
    if (!answer.moved) return message(answer.error, "problem");
    const latest = await request({do:"open lua", Lua:{File:base.File}});
    conflict(latest.result);
  }

  // Validation is tied to the displayed buffer. Save repeats it on the
  // server under the write lock and returns the new visual catalog.
  async function save() {
    if (busy || !checked || !dirty()) return;
    const warning = base.File.startsWith(roots[0][1])
      ? "Changing the rules can invalidate saves and recordings. Run mise run check after editing."
      : "This changes the scenario fixtures only.";
    if (!await sure("Save Lua changes?", base.File + "\n" + warning, "Save Lua")) return;
    return run(async () => {
      message("Saving…");
      const send = repairing ? request : ask;
      const answer = await send({do:"save lua", Lua:payload()});
      if (answer.error) return failed(answer);
      finish();
      if (repairing) location.reload();
    });
  }

  function discard() {
    return sure("Discard Lua changes?", "You’ll lose your unsaved edits to " + base.File + ".", "Discard changes");
  }

  function finish() {
    editor.destroy();
    editor = base = undefined;
    text = "";
    dialog.close();
  }

  async function close() {
    if (!busy && (!dirty() || await discard())) finish();
  }
  // Recovery covers normal work. Also warn in browsers before navigating
  // away from edits, including the startup repair screen.
  window.addEventListener("beforeunload", event => {
    if (dirty()) {
      event.preventDefault();
      event.returnValue = true;
    }
  });
  dialog.oncancel = event => { event.preventDefault(); close(); };
  $("close").onclick = close;
  $("check").onclick = validate;
  $("save").onclick = save;
  $("reset").onclick = async () => {
    if (!await discard()) return;
    const {createEditor} = await import("./codemirror.js");
    show(createEditor, base, {});
  };
  $("reload").onclick = () => open({File:base.File});
  for (const key of ["undo", "redo", "find", "go"]) $(key).onclick = () => editor[key]();
  menu.onchange = () => {
    const File = menu.value;
    menu.value = base.File;
    open({File});
  };

  return {
    open: () => open(),
    link(source, space = "game", label = "Edit Lua") {
      const target = locationOf(source, space);
      return target.File ? make("button", {type:"button", class:"plain small edit-lua",
        title:"Open " + target.File, onclick:()=>open(target)}, label) : "";
    },
    keep,
    restore: draft => open({File:draft.File}, draft),
    repair: error => {
      repairing = true;
      const file = error.match(/^(.+?\.lua)(?: line:|:| at EOF)/)?.[1];
      return open({File:file && roots[0][1]+file}, undefined, error);
    },
  };
}
