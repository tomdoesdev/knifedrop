// The only CodeMirror-specific code. Studio imports this small interface
// on demand and owns all file access, recovery and validation.
import { EditorState } from "@codemirror/state";
import { EditorView, keymap, lineNumbers, highlightActiveLine, highlightActiveLineGutter, highlightSpecialChars } from "@codemirror/view";
import { defaultKeymap, history, historyKeymap, indentWithTab, undo, redo, undoDepth, redoDepth } from "@codemirror/commands";
import { HighlightStyle, StreamLanguage, syntaxHighlighting, bracketMatching, indentOnInput } from "@codemirror/language";
import { search, searchKeymap, openSearchPanel, gotoLine } from "@codemirror/search";
import { lua } from "@codemirror/legacy-modes/mode/lua";
import { tags } from "@lezer/highlight";

const colors = HighlightStyle.define([
  { tag: tags.comment, color: "var(--quiet)", fontStyle: "italic" },
  { tag: tags.keyword, color: "var(--lua-keyword)", fontWeight: "600" },
  { tag: tags.string, color: "var(--lua-string)" },
  { tag: [tags.number, tags.bool, tags.null], color: "var(--main)" },
  { tag: tags.standard(tags.variableName), color: "var(--lua-builtin)" },
]);

// CodeMirror uses a single character for each line break. Keep untouched
// lines in their original format, even in files with mixed LF and CRLF.
function updateText(text, update, newline) {
  const parts = text.split(/(\r\n?|\n)/);
  const starts = [0];
  for (let i = 1; i < parts.length; i += 2) starts.push(starts.at(-1) + parts[i-1].length + parts[i].length);
  const offset = pos => {
    const line = update.startState.doc.lineAt(pos);
    return starts[line.number-1] + pos - line.from;
  };
  let next = "", last = 0;
  update.changes.iterChanges((from, to, _a, _b, insert) => {
    next += text.slice(last, offset(from)) + insert.sliceString(0, undefined, newline);
    last = offset(to);
  });
  return next + text.slice(last);
}

export function createEditor(parent, initial, {changed, cursor, review}) {
  const newline = initial.match(/\r\n?|\n/)?.[0] ?? "\n";
  let text = initial;
  const view = new EditorView({
    parent, doc: initial,
    extensions: [
      EditorState.tabSize.of(2), EditorView.contentAttributes.of({"aria-label":"Lua source", spellcheck:"false"}),
      StreamLanguage.define(lua), syntaxHighlighting(colors), bracketMatching(), indentOnInput(),
      lineNumbers(), highlightActiveLine(), highlightActiveLineGutter(), highlightSpecialChars(),
      history(), search({top:true}), EditorView.lineWrapping,
      keymap.of([{key:"Mod-s", run: () => {review(); return true;}},
        ...searchKeymap, ...historyKeymap, ...defaultKeymap, indentWithTab,
        // Native dialogs close on Escape. Keep CodeMirror’s Escape then
        // Tab shortcut available to keyboard users leaving the editor.
        {key:"Escape", run:view => { view.setTabFocusMode(2000); return true; }},
      ]),
      EditorView.updateListener.of(update => {
        if (update.docChanged) {
          text = updateText(text, update, newline);
          changed(text, undoDepth(update.state), redoDepth(update.state));
        }
        if (update.selectionSet || update.docChanged) {
          const pos = update.state.selection.main.head, line = update.state.doc.lineAt(pos);
          cursor(line.number, pos - line.from + 1);
        }
      }),
    ]
  });
  function jump(number) {
    const doc = view.state.doc, pos = doc.line(Math.max(1, Math.min(number, doc.lines))).from;
    view.dispatch({selection:{anchor:pos}, effects:EditorView.scrollIntoView(pos, {y:"center"})});
    view.focus();
  }
  const command = run => () => { view.focus(); run(view); };
  return {
    jump, undo: command(undo), redo: command(redo), find: command(openSearchPanel), go: command(gotoLine),
    destroy: () => view.destroy(),
  };
}
