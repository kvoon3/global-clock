package main

import (
	"math"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

const (
	scriptInkKindSolid    = "solid"
	scriptInkKindGradient = "gradient"
	scriptInkKindGlass    = "glass"
)

type scriptInkPreset struct {
	Kind          string
	ID            string
	LabelKey      string
	Stops         []ui.GradientStop
	Angle         float32
	Refract       float32
	Chroma        float32
	EdgeHL        float32
	Spec          float32
	Fresnel       float32
	Sat           float32
	Mag           float32
	Blur          float32
	Tint          ui.Color
	Fill          float32
	FallbackLight ui.Color
	FallbackDark  ui.Color
}

var scriptInkPresets = []scriptInkPreset{
	{
		Kind: scriptInkKindGradient, ID: "sunset", LabelKey: "ink_gradient_sunset", Angle: 105,
		Stops: []ui.GradientStop{{Color: ui.Hex("#ffb347"), At: 0}, {Color: ui.Hex("#ff5e62"), At: 0.48}, {Color: ui.Hex("#c94b9c"), At: 1}},
	},
	{
		Kind: scriptInkKindGradient, ID: "ocean", LabelKey: "ink_gradient_ocean", Angle: 90,
		Stops: []ui.GradientStop{{Color: ui.Hex("#22d3ee"), At: 0}, {Color: ui.Hex("#0ea5e9"), At: 0.35}, {Color: ui.Hex("#3b82f6"), At: 0.7}, {Color: ui.Hex("#4f46e5"), At: 1}},
	},
	{
		Kind: scriptInkKindGradient, ID: "aurora", LabelKey: "ink_gradient_aurora", Angle: 135,
		Stops: []ui.GradientStop{{Color: ui.Hex("#34d399"), At: 0}, {Color: ui.Hex("#22d3ee"), At: 0.35}, {Color: ui.Hex("#60a5fa"), At: 0.65}, {Color: ui.Hex("#8b5cf6"), At: 1}},
	},
	{
		Kind: scriptInkKindGradient, ID: "candy", LabelKey: "ink_gradient_candy", Angle: 65,
		Stops: []ui.GradientStop{{Color: ui.Hex("#ff6bcb"), At: 0}, {Color: ui.Hex("#ff8fab"), At: 0.45}, {Color: ui.Hex("#a78bfa"), At: 1}},
	},
	{
		Kind: scriptInkKindGradient, ID: "gold", LabelKey: "ink_gradient_gold", Angle: 180,
		Stops: []ui.GradientStop{{Color: ui.Hex("#ffc93c"), At: 0}, {Color: ui.Hex("#f59e0b"), At: 0.35}, {Color: ui.Hex("#d97706"), At: 0.7}, {Color: ui.Hex("#b45309"), At: 1}},
	},
	{
		Kind: scriptInkKindGradient, ID: "neon", LabelKey: "ink_gradient_neon", Angle: 90,
		Stops: []ui.GradientStop{{Color: ui.Hex("#00e5ff"), At: 0}, {Color: ui.Hex("#7b61ff"), At: 0.5}, {Color: ui.Hex("#ff3cac"), At: 1}},
	},
	{
		Kind: scriptInkKindGradient, ID: "galaxy", LabelKey: "ink_gradient_galaxy", Angle: 150,
		Stops: []ui.GradientStop{{Color: ui.Hex("#4f46e5"), At: 0}, {Color: ui.Hex("#8b5cf6"), At: 0.4}, {Color: ui.Hex("#d946ef"), At: 0.75}, {Color: ui.Hex("#38bdf8"), At: 1}},
	},
	{
		Kind: scriptInkKindGradient, ID: "mint", LabelKey: "ink_gradient_mint", Angle: 180,
		Stops: []ui.GradientStop{{Color: ui.Hex("#16c79a"), At: 0}, {Color: ui.Hex("#2dd4bf"), At: 0.5}, {Color: ui.Hex("#84cc16"), At: 1}},
	},
	{
		Kind: scriptInkKindGlass, ID: "clear", LabelKey: "ink_glass_clear",
		Refract: 0.16, Chroma: 0.10, EdgeHL: 0.45, Spec: 0.55, Fresnel: 1.0, Mag: 0.12,
		Blur: 0.4, Tint: ui.RGBA(255, 255, 255, 0.06), Fill: 0.62,
		FallbackLight: ui.Hex("#93a9c6"), FallbackDark: ui.Hex("#dbeafe"),
	},
	{
		Kind: scriptInkKindGlass, ID: "frosted", LabelKey: "ink_glass_frosted",
		Refract: 0.12, Chroma: 0.08, EdgeHL: 0.35, Spec: 0.40, Fresnel: 0.8, Sat: -0.05, Mag: 0.08,
		Blur: 6, Tint: ui.RGBA(248, 250, 252, 0.34), Fill: 0.85,
		FallbackLight: ui.Hex("#7187a4"), FallbackDark: ui.Hex("#cbd5e1"),
	},
	{
		Kind: scriptInkKindGlass, ID: "prism", LabelKey: "ink_glass_prism",
		Refract: 0.20, Chroma: 0.45, EdgeHL: 0.50, Spec: 0.65, Fresnel: 1.2, Sat: 0.35, Mag: 0.15,
		Blur: 2.5, Tint: ui.RGBA(226, 222, 255, 0.10), Fill: 0.72,
		FallbackLight: ui.Hex("#8391c9"), FallbackDark: ui.Hex("#ddd6fe"),
	},
}

func lookupScriptInkPreset(kind, id string) (scriptInkPreset, bool) {
	kind = strings.ToLower(strings.TrimSpace(kind))
	id = strings.ToLower(strings.TrimSpace(id))
	for _, p := range scriptInkPresets {
		if p.Kind == kind && p.ID == id {
			return p, true
		}
	}
	return scriptInkPreset{}, false
}

func scriptInkPresetsFor(kind string) []scriptInkPreset {
	var out []scriptInkPreset
	for _, p := range scriptInkPresets {
		if p.Kind == kind {
			out = append(out, p)
		}
	}
	return out
}

func parseScriptInkPresetSpec(spec string) (kind, id string, ok bool) {
	low := strings.ToLower(strings.TrimSpace(spec))
	kindPart, idPart, found := strings.Cut(low, ":")
	if !found {
		return "", "", false
	}
	preset, found := lookupScriptInkPreset(kindPart, idPart)
	if !found {
		return "", "", false
	}
	return preset.Kind, preset.ID, true
}

func normalizeScriptInkSpec(spec string) string {
	kind, id, ok := parseScriptInkPresetSpec(spec)
	if !ok {
		return ""
	}
	return kind + ":" + id
}

func scriptInkKind(spec string) string {
	if kind, _, ok := parseScriptInkPresetSpec(spec); ok {
		return kind
	}
	return scriptInkKindSolid
}

func scriptInkPresetFor(spec string) (scriptInkPreset, bool) {
	kind, id, ok := parseScriptInkPresetSpec(spec)
	if !ok {
		return scriptInkPreset{}, false
	}
	return lookupScriptInkPreset(kind, id)
}

func defaultScriptInkSpec(kind string) string {
	for _, p := range scriptInkPresets {
		if p.Kind == kind {
			return p.Kind + ":" + p.ID
		}
	}
	return ""
}

func scriptInkKindLabelKey(kind string) string {
	switch kind {
	case scriptInkKindGradient:
		return "ink_kind_gradient"
	case scriptInkKindGlass:
		return "ink_kind_glass"
	default:
		return "ink_kind_solid"
	}
}

const gradientShaderSrc = `package main

var C0 vec4
var C1 vec4
var C2 vec4
var C3 vec4
var P1 float
var P2 float
var P3 float
var Dir vec2
var Alpha float

func ramp(t float) vec3 {
	if t <= P1 {
		return mix(C0.rgb, C1.rgb, clamp(t/max(P1, 0.0001), 0.0, 1.0))
	}
	if t <= P2 {
		return mix(C1.rgb, C2.rgb, clamp((t-P1)/max(P2-P1, 0.0001), 0.0, 1.0))
	}
	if t <= P3 {
		return mix(C2.rgb, C3.rgb, clamp((t-P2)/max(P3-P2, 0.0001), 0.0, 1.0))
	}
	return C3.rgb
}

func Fragment(dst vec4, pos vec2) vec4 {
	sz := max(rectSize(), vec2(0.0001))
	dir := Dir
	dl := length(dir)
	if dl < 0.0001 {
		dir = vec2(1.0, 0.0)
		dl = 1.0
	}
	dir = dir / dl
	rel := pos - sz*0.5
	extent := 0.5 * (abs(dir.x)*sz.x + abs(dir.y)*sz.y)
	t := 0.5 + dot(rel, dir) / max(2.0*extent, 0.0001)
	col := ramp(clamp(t, 0.0, 1.0))
	a := clamp(Alpha, 0.0, 1.0)
	return vec4(col*a, a)
}
`

const glassShaderSrc = `package main

var Refract float
var Chroma float
var EdgeHL float
var Spec float
var Fresnel float
var Sat float
var Mag float
var Tint vec4
var Fallback vec4
var Fill float
var BackdropEmpty float

func bevelHeight(d, zR float) float {
	if d <= 0.0 {
		return 0.0
	}
	t := pow(clamp(d/zR, 0.0, 1.0), 1.0/1.4)
	return zR * sqrt(1.0 - (1.0-t)*(1.0-t))
}

func field(pos vec2, w float) float {
	acc := layerSample(pos).a
	acc = acc + layerSample(pos + vec2(w, 0.0)).a
	acc = acc + layerSample(pos - vec2(w, 0.0)).a
	acc = acc + layerSample(pos + vec2(0.0, w)).a
	acc = acc + layerSample(pos - vec2(0.0, w)).a
	return acc / 5.0
}

func dims(k float) float {
	return pow(clamp(k, 0.0, 1.0), 1.0/2.2)
}

func dims2(k vec3) vec3 {
	return pow(clamp(k, vec3(0.0), vec3(1.0)), vec3(1.0/2.2))
}

func LayerEffect(pos vec2) vec4 {
	cov := layerSample(pos).a
	if cov <= 0.004 && BackdropEmpty <= 0.0 {
		return vec4(0.0, 0.0, 0.0, 0.0)
	}
	sz := max(rectSize(), vec2(0.0001))
	winScale := clamp(min(sz.x, sz.y)/260.0, 0.5, 1.5)
	stepLen := winScale * 1.8

	w := 3.4 * winScale
	e := 2.0 * winScale

	ar := layerSample(pos + vec2(stepLen, 0.0)).a
	al := layerSample(pos - vec2(stepLen, 0.0)).a
	ad := layerSample(pos + vec2(0.0, stepLen)).a
	au := layerSample(pos - vec2(0.0, stepLen)).a
	g := vec2(ar-al, ad-au)
	gl := length(g)
	edge := clamp(gl * 1.35, 0.0, 1.0)

	dC := w * field(pos, w)
	hGrad := vec2(0.0, 0.0)
	if dC < w*0.999 {
		hR := bevelHeight(w*field(pos + vec2(e, 0.0), w), w)
		hL := bevelHeight(w*field(pos - vec2(e, 0.0), w), w)
		hU := bevelHeight(w*field(pos + vec2(0.0, e), w), w)
		hD := bevelHeight(w*field(pos - vec2(0.0, e), w), w)
		hGrad = vec2(hR-hL, hU-hD) / (2.0 * e)
	}
	hC := bevelHeight(dC, w)
	N := normalize(vec3(-hGrad.x, -hGrad.y, 1.0))

	depth := smoothstep(0.0, w, dC)

	ior := 1.5
	refrPow := 1.0 - 1.0/ior
	thickness := hC * 2.0
	thickNorm := thickness / max(w*2.0, 1.0)
	exitRefr := hGrad * refrPow
	entryRefr := hGrad * refrPow
	throughRefr := entryRefr * thickNorm * 0.5
	refrPx := (exitRefr + entryRefr + throughRefr) * Refract * 30.0

	caS := Chroma * 18.0 * (edge*0.7 + 0.3) * 2.0
	caPx := N.xy * caS
	base := pos + refrPx
	base = base * (1.0 / (1.0 + Mag*hC/w))

	bR := backdropSample(base + caPx)
	bG := backdropSample(base)
	bB := backdropSample(base - caPx)
	b := backdropSample(base)
	col := vec3(bR.r, bG.g, bB.b)

	rgb := b.rgb + Fallback.rgb * (1.0 - b.a)
	rgb = mix(rgb, Tint.rgb, Tint.a)
	col = mix(col, rgb, 1.0 - b.a)

	lum := dot(col, vec3(0.299, 0.587, 0.114))
	col = mix(vec3(lum), col, 1.0 + Sat)
	col = mix(col, col * vec3(0.92, 0.95, 1.05), Tint.a * 0.5)
	col = col * (1.0 + 0.06 * depth)

	fres := pow(clamp(1.0 - N.z, 0.0, 1.0), 6.0) * Fresnel

	v := vec3(0.0, 0.0, 1.0)
	l1 := normalize(vec3(0.4, 0.7, 1.0))
	h1 := normalize(l1 + v)
	sp1 := pow(max(dot(N, h1), 0.0), 90.0)
	l2 := normalize(vec3(-0.3, -0.5, 1.0))
	h2 := normalize(l2 + v)
	sp2 := pow(max(dot(N, h2), 0.0), 50.0) * 0.3
	l3 := normalize(vec3(0.1, 0.3, 1.0))
	spB := pow(max(dot(N, l3), 0.0), 6.0) * 0.05
	l4 := normalize(vec3(0.0, 0.9, 0.4))
	h4 := normalize(l4 + v)
	sp4 := pow(max(dot(N, h4), 0.0), 120.0) * 0.6
	totalSpec := (sp1 + sp2 + spB + sp4) * Spec

	strokeBand := smoothstep(0.10, 0.30, cov) * (1.0 - smoothstep(0.30, 0.55, cov))
	topBias := 0.5 + 0.5 * (1.0 - pos.y / sz.y)
	innerStroke := strokeBand * (0.4 + 0.6 * topBias)

	rim := edge * EdgeHL * 0.22
	innerGlow := (1.0 - smoothstep(0.0, 5.0*winScale, dC)) * EdgeHL * 0.15

	envRefl := (N.y * 0.5 + 0.5) * fres * 0.08

	fin := col
	fin = fin + vec3(totalSpec)
	fin = fin + vec3(rim + innerGlow)
	fin = fin + vec3(innerStroke * EdgeHL * 0.55)
	fin = fin + vec3(envRefl)
	fin = mix(fin, vec3(1.0), fres * 0.2)

	n := vec2(0.0, -1.0)
	if gl > 0.0001 {
		n = g / gl
	}
	up := clamp(-n.y, 0.0, 1.0)
	right := clamp(n.x, 0.0, 1.0)
	left := clamp(-n.x, 0.0, 1.0)
	down := clamp(n.y, 0.0, 1.0)
	innerBand := 1.0 - smoothstep(w*0.024, w*0.19, dC)
	deepBand := 1.0 - smoothstep(w*0.13, w*0.73, dC)
	hx := (dC - w*0.45) / (w*0.26)
	ring := exp(-hx*hx)
	col = col * dims(1.0 - innerBand*(up + left*0.6 + right*0.3 + down*0.15)*0.66)
	col = col * dims(1.0 - deepBand*left*0.6)
	col = col * dims(1.0 - ring*(right*0.9 + up*0.5 + left*0.4 + down*0.3)*0.45)

	topLight := (1.0 - smoothstep(-0.05, 0.75, 2.0*pos.y/sz.y - 1.0)) * 0.21 + 0.04
	warm := vec3(1.0, 1.0, 0.72) * topLight
	fin = dims2(vec3(1.0) - warm) * fin

	caustic := vec3(1.0, 0.92, 0.86) * smoothstep(0.72, 0.98, 1.0-depth) * down * 0.30
	fin = fin + caustic

	toLight := abs(n.x + n.y)
	along := dC / (1.22 * winScale * sqrt(max(1.0, toLight)))
	if along < 1.0 {
		fin = mix(fin, vec3(1.0), 0.5 * pow(min(1.0, toLight), 1.5) * (1.0 - pow(along, 1.5)))
	}

	fin = clamp(fin, vec3(0.0), vec3(1.0))

	a := clamp(cov, 0.0, 1.0)
	if BackdropEmpty <= 0.5 {
		return vec4(fin*a, a)
	}

	mt := mix(Fallback.rgb, vec3(1.0), (1.0 - pos.y/sz.y) * 0.65)
	mt = mix(mt, vec3(1.0), rim + innerGlow*0.5)
	mt = mt + vec3(totalSpec + envRefl + innerStroke*EdgeHL*0.55 + caustic)
	mt = clamp(mt, vec3(0.0), vec3(1.0))
	mt = mt * dims2(vec3(1.0) - warm)
	da := a * Fill

	s1 := layerSample(pos - vec2(0.0, 2.0*w)).a
	s2 := layerSample(pos - vec2(0.0, 3.3*w)).a
	s3 := layerSample(pos - vec2(1.3*w, 2.7*w)).a
	s4 := layerSample(pos + vec2(1.3*w, -2.7*w)).a
	s5 := layerSample(pos - vec2(0.0, 4.5*w)).a
	sh := max(s1, max(s2*0.5, max(max(s3, s4)*0.35, s5*0.22)))
	sa := 0.40 * sh * (1.0 - a)
	fa := da + sa*(1.0-da)
	return vec4(mt*da, fa)
}

`

var (
	gradientShader = shader.MustCompile(gradientShaderSrc)
	glassShader    = shader.MustCompile(glassShaderSrc)
)

func centeredSpanPlacement(span ui.Span, cx, cy float32) (layout *ui.TextLayout, x, y, w, h float32) {
	layout = shapedSpan(span)
	w, h = layout.Size()
	baseline := float32(0)
	ratio := float32(opticalBaselineRatio)
	if lines := layout.Lines(); len(lines) > 0 {
		baseline = lines[0].Baseline
		if span.Size > 0 {
			descent := lines[0].Descent / span.Size
			ratio -= 0.184 * (descent - 0.25)
			ratio = min(max(ratio, 0.28), 0.40)
		}
	}
	return layout, cx - w/2, cy + span.Size*ratio - baseline, w, h
}

func paddedGradientStops(stops []ui.GradientStop) [4]ui.GradientStop {
	var out [4]ui.GradientStop
	if len(stops) == 0 {
		return out
	}
	for i := range out {
		if i < len(stops) {
			out[i] = stops[i]
		} else {
			out[i] = stops[len(stops)-1]
		}
	}
	out[3].At = 1
	return out
}

func drawGradientScriptSpan(p *ui.Painter, cx, cy float32, span ui.Span, preset scriptInkPreset, alpha float32) {
	if alpha <= 0.001 || span.Text == "" {
		return
	}
	layout, x, y, w, h := centeredSpanPlacement(span, cx, cy)
	shadow := span.Size * 0.02
	p.TextLayout(layout, x+shadow*0.75, y+shadow*1.25, ui.RGBA(0, 0, 0, 0.34*alpha))
	stops := paddedGradientStops(preset.Stops)
	rad := float64(preset.Angle) * math.Pi / 180
	opts := shader.Options{Uniforms: map[string]any{
		"C0": stops[0].Color, "C1": stops[1].Color, "C2": stops[2].Color, "C3": stops[3].Color,
		"P1": stops[1].At, "P2": stops[2].At, "P3": stops[3].At,
		"Dir":   [2]float32{float32(math.Sin(rad)), float32(-math.Cos(rad))},
		"Alpha": alpha,
	}}
	box := ui.Rect{X: x, Y: y, W: w, H: h}
	gradientShader.Fill(p, box, opts, func() {
		p.TextLayout(layout, x, y, ui.RGB(255, 255, 255))
	})
}

func scriptGlassEffect(spec string, dark bool, size float32, emptyBackdrop bool) (shader.Effect, bool) {
	preset, ok := scriptInkPresetFor(spec)
	if !ok || preset.Kind != scriptInkKindGlass {
		return shader.Effect{}, false
	}
	scale := min(max(size/260, 0.55), 1.5)
	fallback := preset.FallbackLight
	if dark {
		fallback = preset.FallbackDark
	}
	empty := float32(0)
	if emptyBackdrop {
		empty = 1
	}
	return glassShader.Effect(shader.Options{
		BackdropBlur: preset.Blur * scale,
		Uniforms: map[string]any{
			"Refract":       preset.Refract,
			"Chroma":        preset.Chroma,
			"EdgeHL":        preset.EdgeHL,
			"Spec":          preset.Spec,
			"Fresnel":       preset.Fresnel,
			"Sat":           preset.Sat,
			"Mag":           preset.Mag,
			"Tint":          preset.Tint,
			"Fallback":      fallback,
			"Fill":          preset.Fill,
			"BackdropEmpty": empty,
		},
	}), true
}
