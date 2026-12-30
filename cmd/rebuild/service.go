package main

import (
	"fmt"
	"knifedrop/engine"
)

func roomDetail(c engine.Room) string {
	switch c.Kind {
	case "shop":
		return fmt.Sprintf("%s · %s", c.Prize, engine.Count(c.Price, "coin"))
	case "bargain":
		return fmt.Sprintf("%s · +1 threat or −%d max HP at cap", c.Prize, c.MaxCost)
	}
	if c.Danger != "" {
		return c.Danger
	}
	return c.Benefit
}

// Entering a service only browses it. Acceptance always uses the exact
// numbered command, including the two input identities at a forge.
func (a *screens) service(p, q pen) {
	v := a.view
	q.fitted(bold, 65, 540, 92, 935, candle, middle, v.Active.Name)
	if v.Active.Kind == "smith" {
		a.recipes(p, q)
	} else {
		q.fitted(bold, 52, 540, 209, 950, cream, middle, v.Active.Prize)
		q.fittedParagraph(32, 540, 265, 945, 99, bone, v.Active.Benefit)
		q.fittedParagraph(34, 540, 385, 930, 142, pale, engine.Terms(v))
		action := pick(v.Active.Kind == "shop", "buy", "accept")
		if a.available(action) {
			a.button(p, action, v.Active.ID, 1130, 732, 495, pick(action == "buy", "Buy", "Accept"))
		} else {
			q.write(label, 30, 540, 576, fog, middle, "Cannot afford this offer")
		}
	}
	a.link(p, "leave", 0, 1130, 824, 370, "Return to stacks")
}

func (a *screens) recipes(p, q pen) {
	list := a.view.Merges
	if len(list) == 0 {
		q.write(label, 36, 540, 338, bone, middle, "No matching pieces yet.")
		return
	}
	start := a.page * 3
	for i, m := range list[start:min(len(list), start+3)] {
		y := 193. + float64(i)*151
		text := fmt.Sprintf("%s + %s → %s", a.ingredient(m.Left), a.ingredient(m.Right), m.Name)
		a.link(p, "forge", engine.ID(start+i), 1130, y+155, 944, text)
		q.fitted(label, 27, 540, y+65, 920, candle, middle, m.Text)
	}
	a.pager(p, len(list), 3, 821)
}
func (a *screens) ingredient(id engine.ID) string {
	for _, g := range a.view.Gear {
		if g.ID == id {
			return fmt.Sprintf("%s #%d", g.Name, id)
		}
	}
	return ""
}
func (a *app) forge(index engine.ID) {
	m := a.view.Merges[index]
	for _, c := range a.choices {
		if c.Action == "combine" && c.Source == m.Left && c.Target == m.Right {
			a.commit(c)
			return
		}
	}
}
func (a *screens) pager(p pen, total, size int, y float64) {
	if a.page > 0 {
		a.link(p, "page", engine.ID(a.page-1), 525, y, 235, "Previous")
	}
	if (a.page+1)*size < total {
		a.link(p, "page", engine.ID(a.page+1), 1510, y, 235, "Next")
	}
}
