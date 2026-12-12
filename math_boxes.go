package gmd

var symbols = map[string]string{
	"alpha": "α", "beta": "β", "gamma": "γ", "delta": "δ", "epsilon": "ϵ", "varepsilon": "ε", "zeta": "ζ", "eta": "η", "theta": "θ", "vartheta": "ϑ", "iota": "ι", "kappa": "κ", "lambda": "λ", "mu": "μ", "nu": "ν", "xi": "ξ", "pi": "π", "rho": "ρ", "sigma": "σ", "tau": "τ", "upsilon": "υ", "phi": "ϕ", "varphi": "φ", "chi": "χ", "psi": "ψ", "omega": "ω",
	"Gamma": "Γ", "Delta": "Δ", "Theta": "Θ", "Lambda": "Λ", "Xi": "Ξ", "Pi": "Π", "Sigma": "Σ", "Upsilon": "Υ", "Phi": "Φ", "Psi": "Ψ", "Omega": "Ω",
	"sum": "∑", "int": "∫", "iint": "∬", "oint": "∮", "prod": "∏", "infty": "∞", "partial": "∂", "nabla": "∇", "pm": "±", "mp": "∓", "cdot": "·", "times": "×", "div": "÷", "neq": "≠", "ne": "≠", "leq": "≤", "le": "≤", "geq": "≥", "ge": "≥", "approx": "≈", "equiv": "≡", "sim": "∼", "propto": "∝", "to": "→", "rightarrow": "→", "leftarrow": "←", "Rightarrow": "⇒", "Leftrightarrow": "⇔", "forall": "∀", "exists": "∃", "in": "∈", "notin": "∉", "subset": "⊂", "subseteq": "⊆", "cup": "∪", "cap": "∩", "emptyset": "∅", "ldots": "…", "dots": "…", "cdots": "⋯", "langle": "⟨", "rangle": "⟩", "vert": "|", "Vert": "‖", "ell": "ℓ", "hbar": "ℏ", "degree": "°", "otimes": "⊗", "oplus": "⊕",
}

func fraction(top, bottom box, z float64, ink string) box {
	gap := z * .16
	line := z * .055
	w := max(top.w, bottom.w) + .32*z
	axis := top.h + gap
	b := box{w: w, h: axis + line + gap + bottom.h, base: axis + line/2 + .27*z}
	b.place(top, (w-top.w)/2, 0)
	b.rect(0, axis, w, line, 0, ink)
	b.place(bottom, (w-bottom.w)/2, axis+line+gap)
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
		if up.w > 0 {
			top = up.h + gap
		}
		if down.w > 0 {
			bottom = down.h + gap
		}
		w := max(a.w, up.w, down.w)
		b := box{w: w, h: top + a.h + bottom, base: top + a.base}
		b.place(up, (w-up.w)/2, 0)
		b.place(a, (w-a.w)/2, top)
		b.place(down, (w-down.w)/2, top+a.h+gap)
		return b
	}
	rise := max(.46*z, a.base-.23*z)
	drop := max(.24*z, a.h-a.base+.1*z)
	if up.h > 0 && down.h > 0 {
		drop = max(drop, up.h-up.base-rise+down.base+.1*z)
	}
	base := a.base
	desc := a.h - a.base
	if up.h > 0 {
		base = max(base, up.base+rise)
	}
	if down.h > 0 {
		desc = max(desc, down.h-down.base+drop)
	}
	b := box{w: a.w + max(up.w, down.w) + .08*z, base: base, h: base + desc}
	b.place(a, 0, base-a.base)
	b.place(up, a.w, base-rise-up.base)
	b.place(down, a.w, base+drop-down.base)
	return b
}

func (m *texParser) radical(a, index box, z float64) box {
	gap := .13 * z
	r := m.glyph("√", z, false)
	h := max(z, a.h+2*gap)
	if r.h > 0 {
		r.scale(h / r.h)
	}
	dx := max(0, index.w-r.w*.46)
	x := dx + r.w
	top := h - a.h - gap
	b := box{w: x + a.w + gap, h: h, base: top + a.base}
	b.place(index, 0, .15*h-index.h*.25)
	b.place(r, dx, 0)
	b.rect(x-.12*r.w, 0, a.w+gap+.12*r.w, .055*z, 0, m.theme.Math)
	b.place(a, x, top)
	return b
}

func (m *texParser) accent(name string, a box, z float64) box {
	if name == "vec" || name == "hat" {
		str := "→"
		if name == "hat" {
			str = "^"
		}
		mark := m.glyph(str, z*.68, false)
		y := mark.h + z*.09
		w := max(mark.w, a.w)
		b := box{w: w, h: y + a.h, base: y + a.base}
		b.place(mark, (w-mark.w)/2, 0)
		b.place(a, (w-a.w)/2, y)
		return b
	}
	gap := z * .16
	top, line := gap, 0.
	if name == "underline" {
		top = 0
		line = a.h + gap*.6
	}
	b := box{w: a.w, h: a.h + gap, base: a.base + top}
	b.place(a, 0, top)
	b.rect(0, line, a.w, z*.05, 0, m.theme.Math)
	return b
}
