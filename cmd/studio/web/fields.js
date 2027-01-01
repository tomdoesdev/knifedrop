import { make } from "./make.js";

// Keep authored map keys untouched. Only record field names use the Lua
// spelling supplied by the loader. Editing one value never emits a script.
function literal(field, value) {
  if (field.Kind === "struct") {
    const parts = field.Children.filter(child => value?.[child.Name] != null)
      .filter(child => !["", false, 0].includes(value[child.Name]))
      .map(child => [child, literal(child, value[child.Name])])
      .filter(([child, text]) => child.Kind !== "struct" || text !== "{}")
      .map(([child, text]) => child.Key + "=" + text);
    return "{" + parts.join(", ") + "}";
  }
  if (field.Kind === "slice") return "{" + value.map(x => literal(field.Element,x)).join(", ") + "}";
  if (field.Kind === "map") return "{" + Object.entries(value).map(([k,v]) =>
    "[" + JSON.stringify(k) + "]=" + literal(field.Element,v)).join(", ") + "}";
  return JSON.stringify(value);
}

// Keep hand-written Lua, comments and named functions byte for byte. A
// definition has one generated assignment, replaced in place on later edits.
export function revise(source, section, key, value) {
  const map = section.Kind === "map";
  const path = "pack." + section.Key + (map ? "[" + JSON.stringify(key) + "]" : "");
  const line = path + " = " + literal(map ? section.Element : section, value) + " -- Studio";
  const lines = source.split("\n");
  const index = lines.findIndex(s => s.startsWith(path + " = ") && s.endsWith(" -- Studio"));
  const end = lines.findLastIndex(s => s.trim() === "return pack");
  if (end < 0) throw Error("Form editing needs a final return pack. Open Lua to edit this source.");
  if (index >= 0) lines[index] = line;
  else lines.splice(end, 0, line);
  return lines.join("\n");
}

function empty(f) {
  return {struct:{},slice:[],map:{},int:0,bool:false,string:""}[f.Kind];
}

// Fixed choices come from the engine, and names from what's in the pack.
function choices(f, doc) {
  const fixed = {When:doc.Hooks,To:doc.Reaches,Op:doc.Actions}[f.Name];
  const named = {Script:"Scripts",Effect:"Effects",Aura:"Auras",Enemy:"Enemies",Move:"Moves"}[f.Name];
  return fixed ?? (f.Kind === "string" ? doc.Choices[f.Key] : null) ?? (named && Object.keys(doc.Pack[named] ?? {}).map(Name => ({Name,Label:Name})));
}

function primitive(f, value, write, doc) {
  const rows = choices(f, doc);
  let control;
  if (rows) {
    const none = rows.some(x => x.Name === "") ? [] : [make("option",{value:""},"None")];
    control = make("select", {}, ...none,
      ...rows.map(x => make("option",{value:x.Name},x.Label)));
    control.value = value ?? "";
  } else {
    control = make("input",{type:f.Kind === "int" ? "number" : f.Kind === "bool" ? "checkbox" : "text"});
    if (f.Kind === "bool") control.checked = value;
    else control.value = value ?? empty(f);
  }
  control.oninput = () => write(f.Kind === "bool" ? control.checked : f.Kind === "int" ? Number(control.value) : control.value);
  return make("label",{},f.Name,control);
}

// A shape is easier to read as a picture than as a list of rows.
function drawing(f, value, write) {
  const box = make("textarea",{class:"drawing",rows:4,spellcheck:false,placeholder:"##\n#."});
  box.value = (value ?? []).join("\n");
  box.oninput = () => write(box.value.split("\n").map(row => row.trim()).filter(Boolean));
  return make("label",{},f.Name + " · # is a cell, . is a gap",box);
}

// A part with its own fields needs a heading. An effect has an aura to give
// and another to check for, and nothing else tells them apart.
function group(title, open, ...content) {
  return make("details",{class:"group",open},make("summary",{},title),...content);
}

function inUse(value) {
  return Object.values(value ?? {}).some(x => !["", false, 0].includes(x));
}

// Lists can be empty, so consult the schema for the element type rather
// than trying to infer it from the first authored example.
export function fields(f, value, write, doc) {
  if (f.Kind === "struct") {
    const obj = value ?? {};
    return make("div",{class:"fields"}, ...f.Children.map(child => {
      const part = fields(child, obj[child.Name], v => { obj[child.Name] = v; write(obj); }, doc);
      return child.Kind === "struct" ? group(child.Name, inUse(obj[child.Name]), part) : part;
    }));
  }
  if (!["slice","map"].includes(f.Kind)) return primitive(f,value,write,doc);
  if (["Shape","Rows"].includes(f.Name)) return drawing(f,value,write);
  const obj = value ?? empty(f);
  const content = make("div");
  function update() {
    content.replaceChildren();
    for (const [key,v] of Object.entries(obj)) {
      const element = f.Element.Name ? f.Element : {...f.Element, Name:Array.isArray(obj) ? "Step " + (Number(key) + 1) : key};
      const child = fields(element,v,x => { obj[key] = x; write(obj); }, doc);
      const remove = () => {
        if (Array.isArray(obj)) obj.splice(Number(key),1);
        else delete obj[key];
        write(obj); update();
      };
      content.append(make("div",{class:"row"},child,make("button",{onclick:remove},"Remove")));
    }
  }
  update();
  const key = make("input",{placeholder:"Key","aria-label":"New key"});
  const add = () => {
    if (Array.isArray(obj)) obj.push(empty(f.Element));
    else {
      if (!key.value || Object.hasOwn(obj,key.value) || key.value === "__proto__") return;
      obj[key.value] = empty(f.Element);
      key.value = "";
    }
    write(obj); update();
  };
  const bar = make("div",{class:"row"},Array.isArray(obj)?null:key,make("button",{onclick:add},"Add"));
  return group(f.Name, Object.keys(obj).length > 0, content, bar);
}
