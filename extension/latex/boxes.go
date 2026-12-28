package latex

import "github.com/lianhong2758/gmd"

var symbols = map[string]string{
	"alpha": "α", "beta": "β", "gamma": "γ", "delta": "δ", "epsilon": "ϵ", "varepsilon": "ε", "zeta": "ζ", "eta": "η", "theta": "θ", "vartheta": "ϑ", "iota": "ι", "kappa": "κ", "lambda": "λ", "mu": "μ", "nu": "ν", "xi": "ξ", "pi": "π", "rho": "ρ", "sigma": "σ", "tau": "τ", "upsilon": "υ", "phi": "ϕ", "varphi": "φ", "chi": "χ", "psi": "ψ", "omega": "ω",
	"Gamma": "Γ", "Delta": "Δ", "Theta": "Θ", "Lambda": "Λ", "Xi": "Ξ", "Pi": "Π", "Sigma": "Σ", "Upsilon": "Υ", "Phi": "Φ", "Psi": "Ψ", "Omega": "Ω",
	"sum": "∑", "int": "∫", "iint": "∬", "oint": "∮", "prod": "∏", "infty": "∞", "partial": "∂", "nabla": "∇", "pm": "±", "mp": "∓", "cdot": "·", "times": "×", "div": "÷", "neq": "≠", "ne": "≠", "leq": "≤", "le": "≤", "geq": "≥", "ge": "≥", "approx": "≈", "equiv": "≡", "sim": "∼", "propto": "∝", "to": "→", "rightarrow": "→", "leftarrow": "←", "Rightarrow": "⇒", "Leftrightarrow": "⇔", "forall": "∀", "exists": "∃", "in": "∈", "notin": "∉", "subset": "⊂", "subseteq": "⊆", "cup": "∪", "cap": "∩", "emptyset": "∅", "ldots": "…", "dots": "…", "cdots": "⋯", "langle": "⟨", "rangle": "⟩", "vert": "|", "Vert": "‖", "ell": "ℓ", "hbar": "ℏ", "degree": "°", "otimes": "⊗", "oplus": "⊕",
}

func fraction(top, bottom box, z float64, ink string) box {
	gap := z * .16
	line := z * .055
	w := max(top.Width, bottom.Width) + .32*z
	axis := top.Height + gap
	b := box{Width: w, Height: axis + line + gap + bottom.Height, Baseline: axis + line/2 + .27*z}
	b.Place(top, (w-top.Width)/2, 0)
	b.DrawRect(gmd.Rect{X: 0, Y: axis, Width: w, Height: line, Color: ink})
	b.Place(bottom, (w-bottom.Width)/2, axis+line+gap)
	return b
}

// Place limits above and below the operator, but ordinary scripts to its
// right. Both cases preserve the base glyph’s baseline.
//
// 上下限分别放在运算符的上方和下方，普通上下标放在右侧。两种布局都以主体的基线对齐。
func scripts(a, up, down box, z float64, limits bool) box {
	if limits {
		gap := .12 * z
		top, bottom := 0., 0.
		if up.Width > 0 {
			top = up.Height + gap
		}
		if down.Width > 0 {
			bottom = down.Height + gap
		}
		w := max(a.Width, up.Width, down.Width)
		b := box{Width: w, Height: top + a.Height + bottom, Baseline: top + a.Baseline}
		b.Place(up, (w-up.Width)/2, 0)
		b.Place(a, (w-a.Width)/2, top)
		b.Place(down, (w-down.Width)/2, top+a.Height+gap)
		return b
	}
	rise := max(.46*z, a.Baseline-.23*z)
	drop := max(.24*z, a.Height-a.Baseline+.1*z)
	if up.Height > 0 && down.Height > 0 {
		drop = max(drop, up.Height-up.Baseline-rise+down.Baseline+.1*z)
	}
	base := a.Baseline
	desc := a.Height - a.Baseline
	if up.Height > 0 {
		base = max(base, up.Baseline+rise)
	}
	if down.Height > 0 {
		desc = max(desc, down.Height-down.Baseline+drop)
	}
	b := box{Width: a.Width + max(up.Width, down.Width) + .08*z, Baseline: base, Height: base + desc}
	b.Place(a, 0, base-a.Baseline)
	b.Place(up, a.Width, base-rise-up.Baseline)
	b.Place(down, a.Width, base+drop-down.Baseline)
	return b
}

func (m *texParser) radical(a, index box, z float64) box {
	gap := .13 * z
	r := m.glyph("√", z, false)
	h := max(z, a.Height+2*gap)
	if r.Height > 0 {
		r.Scale(h / r.Height)
	}
	dx := max(0, index.Width-r.Width*.46)
	x := dx + r.Width
	top := h - a.Height - gap
	b := box{Width: x + a.Width + gap, Height: h, Baseline: top + a.Baseline}
	b.Place(index, 0, .15*h-index.Height*.25)
	b.Place(r, dx, 0)
	b.DrawRect(gmd.Rect{X: x - .12*r.Width, Y: 0, Width: a.Width + gap + .12*r.Width, Height: .055 * z, Color: m.Theme.Math})
	b.Place(a, x, top)
	return b
}

func (m *texParser) accent(name string, a box, z float64) box {
	if name == "vec" || name == "hat" {
		str := "→"
		if name == "hat" {
			str = "^"
		}
		mark := m.glyph(str, z*.68, false)
		y := mark.Height + z*.09
		w := max(mark.Width, a.Width)
		b := box{Width: w, Height: y + a.Height, Baseline: y + a.Baseline}
		b.Place(mark, (w-mark.Width)/2, 0)
		b.Place(a, (w-a.Width)/2, y)
		return b
	}
	gap := z * .16
	top, line := gap, 0.
	if name == "underline" {
		top = 0
		line = a.Height + gap*.6
	}
	b := box{Width: a.Width, Height: a.Height + gap, Baseline: a.Baseline + top}
	b.Place(a, 0, top)
	b.DrawRect(gmd.Rect{X: 0, Y: line, Width: a.Width, Height: z * .05, Color: m.Theme.Math})
	return b
}
