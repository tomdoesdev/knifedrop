// Making things to put on the page.

export function el(tag, cls, ...children) {
  const e = document.createElement(tag)
  if (cls) e.className = cls
  e.append(...children)
  return e
}

export function button(cls, onclick, ...children) {
  const b = el('button', cls, ...children)
  b.onclick = onclick
  return b
}
