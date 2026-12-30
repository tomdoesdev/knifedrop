import { make } from "./make.js";

// Keep authored map keys untouched. Only record field names use the Lua
// spelling supplied by the loader. Editing one value never emits a script.
function literal(field, value) {
  if (field.Kind === "struct") {
    const parts = field.Children.filter(child => value?.[child.Name] != null)
      .filter(child => !["", false, 0].includes(value[child.Name]))
      .map(child => child.Key + "=" + literal(child, value[child.Name]));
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

function primitive(f, value, write, doc) {
  const options = f.Name === "When" ? doc.Hooks : f.Name === "Op" ? doc.Actions : null;
  let control;
  if (options || f.Name === "Script") {
    const rows = options ?? Object.keys(doc.Pack.Scripts ?? {}).map(Name => ({Name,Label:Name}));
    control = make("select", {}, make("option",{value:""},"None"),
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

// Lists can be empty, so consult the schema for the element type rather
// than trying to infer it from the first authored example.
export function fields(f, value, write, doc) {
  if (f.Kind === "struct") {
    const obj = value ?? {};
    return make("div",{class:"core-fields"}, ...f.Children.map(child =>
      fields(child, obj[child.Name], v => { obj[child.Name] = v; write(obj); }, doc)));
  }
  if (!["slice","map"].includes(f.Kind)) return primitive(f,value,write,doc);
  const obj = value ?? empty(f);
  const content = make("div");
  function update() {
    content.replaceChildren();
    for (const [key,v] of Object.entries(obj)) {
      const child = fields(f.Element,v,x => { obj[key] = x; write(obj); }, doc);
      const remove = () => {
        if (Array.isArray(obj)) obj.splice(Number(key),1);
        else delete obj[key];
        write(obj); update();
      };
      content.append(make("div",{class:"core-row"},child,make("button",{onclick:remove},"Remove")));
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
  const bar = make("div",{class:"core-row"},Array.isArray(obj)?null:key,make("button",{onclick:add},"Add"));
  return make("details",{class:"core-group",open:Object.keys(obj).length>0},make("summary",{},f.Name),content,bar);
}
