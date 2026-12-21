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
	Blur          float32
	Tint          ui.Color
	Edge          ui.Color
	Rim           float32
	Prism         float32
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
		Refract: 7, Blur: 0.4, Tint: ui.RGBA(255, 255, 255, 0.06), Edge: ui.Hex("#ffffff"), Rim: 0.95,
		FallbackLight: ui.Hex("#93a9c6"), FallbackDark: ui.Hex("#dbeafe"),
	},
	{
		Kind: scriptInkKindGlass, ID: "frosted", LabelKey: "ink_glass_frosted",
		Refract: 3.5, Blur: 6, Tint: ui.RGBA(248, 250, 252, 0.34), Edge: ui.Hex("#ffffff"), Rim: 0.72,
		FallbackLight: ui.Hex("#7187a4"), FallbackDark: ui.Hex("#cbd5e1"),
	},
	{
		Kind: scriptInkKindGlass, ID: "prism", LabelKey: "ink_glass_prism",
		Refract: 6, Blur: 2.5, Tint: ui.RGBA(226, 222, 255, 0.10), Edge: ui.Hex("#ffffff"), Rim: 0.95, Prism: 1,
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

const imageInkShaderSrc = `package main

var Origin vec2
var Full vec2
var Alpha float

func Fragment(dst vec4, pos vec2) vec4 {
	isz := max(image0Size(), vec2(1.0))
	sc := max(Full.x/isz.x, Full.y/isz.y)
	vis := Full / sc
	q := (pos+Origin)/sc + (isz-vis)*0.5
	c := image0Sample(q)
	a := clamp(Alpha, 0.0, 1.0)
	return vec4(c.rgb*a*c.a, a*c.a)
}
`

const glassShaderSrc = `package main

var Refract float
var Tint vec4
var Edge vec4
var Fallback vec4
var Rim float
var Prism float
var Light vec2

func hue(t float) vec3 {
	return 0.5 + 0.5*cos(6.2831853*(t + vec3(0.0, 0.3333, 0.6667)))
}

func LayerEffect(pos vec2) vec4 {
	cov := layerSample(pos).a
	if cov <= 0.004 {
		return vec4(0.0, 0.0, 0.0, 0.0)
	}
	sz := max(rectSize(), vec2(0.0001))
	winScale := clamp(min(sz.x, sz.y)/260.0, 0.5, 1.5)
	stepLen := winScale * 1.8
	ar := layerSample(pos + vec2(stepLen, 0.0)).a
	al := layerSample(pos - vec2(stepLen, 0.0)).a
	ad := layerSample(pos + vec2(0.0, stepLen)).a
	au := layerSample(pos - vec2(0.0, stepLen)).a
	g := vec2(ar-al, ad-au)
	gl := length(g)
	n := vec2(0.0, -1.0)
	if gl > 0.0001 {
		n = g / gl
	}
	edge := clamp(gl * 1.35, 0.0, 1.0)
	q := pos - n * (Refract * winScale * (0.35 + 0.65*edge))
	b := backdropSample(q)
	rgb := b.rgb + Fallback.rgb * (1.0 - b.a)
	rgb = mix(rgb, Tint.rgb, Tint.a)
	bl := dot(b.rgb, vec3(0.2126, 0.7152, 0.0722)) / max(b.a, 0.0001)
	lift := (1.0 - smoothstep(0.06, 0.42, bl)) * 0.32 * b.a
	smoke := smoothstep(0.58, 0.95, bl) * 0.26 * b.a
	rgb = mix(rgb, vec3(1.0), lift)
	rgb = mix(rgb, vec3(0.0), smoke)
	uv := pos / sz
	l := Light
	ll := length(l)
	if ll < 0.0001 {
		l = vec2(0.45, 0.85)
		ll = 1.0
	}
	l = l / ll
	lit := clamp(dot(n, l)*0.5 + 0.5, 0.0, 1.0)
	wave := 0.5 + 0.5*sin((uv.x*1.6 + uv.y*1.2)*3.14159 + n.x*0.9)
	rimCol := Edge.rgb
	if Prism > 0.0 {
		rainbow := hue(uv.x*0.9 + uv.y*0.55 + lit*0.35)
		rimCol = mix(Edge.rgb, rainbow, Prism)
		rgb = mix(rgb, hue(uv.x*1.1 + uv.y*0.7 + 0.15), Prism*(0.10 + 0.22*edge))
	}
	rimLit := clamp(Rim * edge * (0.25 + 0.75*lit), 0.0, 1.0)
	rgb = mix(rgb, rimCol, rimLit)
	glint := pow(clamp(lit, 0.0, 1.0), 4.0) * edge * Rim * (0.55 + 0.45*wave)
	rgb = rgb + vec3(glint*0.55, glint*0.55, glint*0.55)
	shade := clamp(dot(n, -l)*0.5 + 0.5, 0.0, 1.0) * edge
	rgb = rgb * (1.0 - 0.28*shade)
	rgb = clamp(rgb, vec3(0.0), vec3(1.0))
	a := clamp(cov, 0.0, 1.0)
	return vec4(rgb*a, a)
}
`

var (
	gradientShader = shader.MustCompile(gradientShaderSrc)
	glassShader    = shader.MustCompile(glassShaderSrc)
	imageInkShader = shader.MustCompile(imageInkShaderSrc)
)

type scriptInkFill struct {
	bitmap *ui.Bitmap
	origin [2]float32
	full   [2]float32
}

func (f scriptInkFill) present() bool { return f.bitmap != nil }

type canvasFillKey struct {
	spec    string
	hour    float32
	elapsed float32
}

func ensureCanvas(cur *ui.Canvas, size [2]int, wPx, hPx int) (*ui.Canvas, [2]int) {
	if cur != nil && size == [2]int{wPx, hPx} {
		return cur, size
	}
	next := [2]int{max(wPx, 1), max(hPx, 1)}
	return ui.NewCanvas(next[0], next[1]), next
}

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

func drawImageScriptSpan(p *ui.Painter, cx, cy float32, span ui.Span, fill scriptInkFill, alpha float32) {
	if alpha <= 0.001 || span.Text == "" || !fill.present() {
		return
	}
	layout, x, y, w, h := centeredSpanPlacement(span, cx, cy)
	shadow := span.Size * 0.02
	p.TextLayout(layout, x+shadow*0.75, y+shadow*1.25, ui.RGBA(0, 0, 0, 0.34*alpha))
	box := ui.Rect{X: x, Y: y, W: w, H: h}
	imageInkShader.Fill(p, box, shader.Options{
		Images: [4]*ui.Bitmap{fill.bitmap},
		Uniforms: map[string]any{
			"Origin": [2]float32{x - fill.origin[0], y - fill.origin[1]},
			"Full":   fill.full,
			"Alpha":  alpha,
		},
	}, func() {
		p.TextLayout(layout, x, y, ui.RGB(255, 255, 255))
	})
}

func scriptGlassEffect(spec string, dark bool, size float32) (shader.Effect, bool) {
	preset, ok := scriptInkPresetFor(spec)
	if !ok || preset.Kind != scriptInkKindGlass {
		return shader.Effect{}, false
	}
	scale := min(max(size/260, 0.55), 1.5)
	fallback := preset.FallbackLight
	if dark {
		fallback = preset.FallbackDark
	}
	return glassShader.Effect(shader.Options{
		BackdropBlur: preset.Blur * scale,
		Uniforms: map[string]any{
			"Refract":  preset.Refract,
			"Tint":     preset.Tint,
			"Edge":     preset.Edge,
			"Fallback": fallback,
			"Rim":      preset.Rim,
			"Prism":    preset.Prism,
			"Light":    [2]float32{0.45, 0.85},
		},
	}), true
}
