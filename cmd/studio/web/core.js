import { make } from "./make.js";
import { sure } from "./question.js";
import { fields, revise } from "./core-fields.js";

const $ = id => document.getElementById("core-" + id);
const dialog = document.getElementById("core");
let doc, base, source, editor, verified, draftKey;
const message = (text, error = false) => {
  $("status").textContent = text;
  $("status").dataset.error = error;
  $("save").disabled = source === base || source !== verified || error;
};
function choose(id, names, initial = "") {
  const el = $(id);
  const current = el.value || initial;
  el.replaceChildren(...names.map(name => make("option",{value:name},name)));
  if (names.includes(current)) el.value = current;
}

// A draft belongs to the revision the editor read. It is never silently
// rebased onto another writer's changes or published by running a trial.
function changed(value) {
  source = value;
  if (value === base) sessionStorage.removeItem(draftKey);
  else sessionStorage.setItem(draftKey, value);
  $("output").replaceChildren();
  message(value === base ? "No changes." : "Draft in this window. Validate before saving.");
}
function section() {
  return doc.Fields.Children.find(f => f.Name === $("group").value);
}
function render(preserve = true) {
  const group = section();
  const definitions = doc.Pack[group.Name];
  const keys = group.Kind === "map" ? Object.keys(definitions ?? {}).sort() : [group.Name];
  if (!preserve) $("entry").value = "";
  choose("entry",keys);
  const key = $("entry").value;
  if (!key) {
    $("fields").textContent = "No definitions yet. Add one in Lua.";
    return;
  }
  const map = group.Kind === "map";
  const value = map ? definitions[key] : definitions;
  const update = v => {
    try {
      const next = revise(source,group,key,v);
      if (map) definitions[key] = v;
      else doc.Pack[group.Name] = v;
      changed(next);
    } catch (e) { message(e.message,true); }
  };
  $("fields").replaceChildren(fields(map ? group.Element : group,value,update,doc));
}

function form() {
  const p = doc.Pack;
  choose("group",doc.Fields.Children.filter(f => f.Element?.Kind !== "script").map(f => f.Name),"Cards");
  for (const [id,name] of [["chapter","Chapters"],["class","Classes"],["enemy","Encounters"]])
    choose(id,Object.keys(p[name]).sort());
  render();
}

function report(data) {
  const lines = (data.Deals ?? []).map((x,i) =>
    (x.Selected ? "✓ " : "  ") + (i+1) + "  " + x.Opening.join(" / ") + "  ·  " + (x.Rejection || x.Score));
  const result = data.Result;
  const trace = (result?.Steps ?? []).map(x =>
    x.Kind + "  #" + x.Source + " → #" + x.Target + "   " + x.Amount + (x.Parent ? "   from step " + x.Parent : "") +
    (x.Parts ?? []).map(part => "\n    " + (part.Amount > 0 ? "+" : "") + part.Amount +
      " " + part.Reason + (part.Source ? " #" + part.Source : "")).join(""));
  const scores = (data.Scores ?? []).map(x => x.Name + "  " + x.Points.toFixed(1) + (x.Partial ? "  ·  partial" : ""));
  const detail = (name,items) => make("details",{class:"core-group"},make("summary",{},name),make("pre",{},items.join("\n")));
  const output = $("output");
  output.replaceChildren(make("h3",{},"Candidate deals"),make("pre",{},lines.join("\n")));
  const winner=data.Deals?.find(x=>x.Selected);
  if (winner?.Routes) output.append(detail("Sample paths to the exit",winner.Routes.map(path =>
    path.Policy + " · " + path.Picks.join(" → ") + " · spaced repeats " + path.Spaced)));
  if (!result) return;
  const state = ({reward:"Won",defeat:"Lost"})[result.Outcome] ?? "Unfinished";
  output.append(make("h3",{},state+" · "+result.Turns+" turns · "+result.HP+" HP"),
    detail("Trial choices",result.Trace ?? []),detail("Ordered effects",trace),
    detail("Base points",scores),make("small",{},"Partial totals omit unpriced effects. These estimates exclude payment difficulty."));
}

async function request(action) {
  const trial = {Seed:Number($("seed").value),Phase:Number($("phase").value),
    Chapter:$("chapter").value,Class:$("class").value,Encounter:$("enemy").value};
  const response = await fetch("/core",action === "open" ? {} : {
    method:"POST",headers:{"Content-Type":"application/json"},
    body:JSON.stringify({Action:action,Source:source,Revision:doc.Revision,Trial:trial})
  });
  if (!response.ok) throw Error(await response.text());
  return response.json();
}

async function perform(action) {
  if (action === "save" && !await sure("Save Core?", "Updating assets/core/core.lua can make previous Core saves incompatible.", "Save Core")) return;
  dialog.inert = true;
  try {
    const data = await request(action);
    if (action === "open") {
      base = source = data.Source;
      doc = data;
      draftKey = "core-draft-" + data.Revision;
      const draft = sessionStorage.getItem(draftKey);
      if (draft && draft !== base) {
        source = draft;
        await showSource();
        message("Recovered the unsaved draft from this window. Validate to open forms.");
        return;
      }
    }
    if (action === "trial") report(data);
    if (data.Problem) {
      if (action === "open") await showSource();
      message(data.Problem,true);
      return;
    }
    doc = data;
    verified = source;
    if (action === "save") {
      sessionStorage.removeItem(draftKey);
      base = source;
      draftKey = "core-draft-" + doc.Revision;
    }
    if (!editor) form();
    message(({open:"Built-in Core pack",save:"Saved Core.",trial:"Trial complete. No player progress written."})[action] ?? "Valid Core pack.");
  } catch (e) { message(e.message,true); }
  finally { dialog.inert = false; }
}

// Use Studio's existing local CodeMirror bundle, including comments and
// named scripts. Returning to the form always recompiles the edited buffer.
async function showSource() {
  const {createEditor} = await import("./codemirror.js");
  $("edit").hidden = true;
  $("source").hidden = false;
  $("mode").textContent = "Show forms";
  editor = createEditor($("source"),source,{changed,cursor:()=>{},review:()=>perform("validate")});
}
function hideSource() {
  editor?.destroy();
  editor = null;
  $("edit").hidden = false;
  $("source").hidden = true;
  $("mode").textContent = "Edit Lua";
}
$("mode").onclick = async () => {
  if (!editor) return showSource();
  await perform("validate");
  if (verified === source && doc.Pack) { hideSource(); form(); }
};
$("open").onclick = async () => {
  dialog.showModal();
  $("output").replaceChildren();
  verified = undefined;
  await perform("open");
};
$("close").onclick = () => dialog.close();
dialog.onclose = hideSource;
$("group").onchange = () => render(false);
$("entry").onchange = () => render();
for (const action of ["validate","trial","save"]) $(action).onclick = () => perform(action);
