package components

import (
	"image/color"
	"math"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"

	"click-guardian/internal/gui/style"
)

// RingState is what the status ring shows.
type RingState int

const (
	RingStopped RingState = iota
	RingActive
	RingFailed
)

const (
	ringSize   = 232
	ringRadius = 0.76 // of half the widget; the rest is room for the lines around it

	startTime  = 650 * time.Millisecond  // colour spreads and the line closes
	stopTime   = 600 * time.Millisecond  // the same, backwards
	shieldTime = 1400 * time.Millisecond // the whole shield sequence
	rippleTime = 900 * time.Millisecond
	idleFrame  = 33 * time.Millisecond // breathing is slow, so it needs fewer frames
)

const ringShader = `
uniform vec2 frame;
uniform vec4 bounds;
uniform float time;
uniform float backR;
uniform float backG;
uniform float backB;
uniform float frontR;
uniform float frontG;
uniform float frontB;
uniform float cover;
uniform float scale;
uniform float bright;
uniform float shield;
uniform float shieldScale;
uniform float check;
uniform float pull;
uniform float ripple0;
uniform float ripple1;
uniform float ripple2;

const float DISC = 0.76;
const float LINE = 0.85;
const float TAU = 6.2831853;

// line is a thin circle of radius r.
float line(float d, float r, float px) {
    return 1.0 - smoothstep(0.5 * px, 1.5 * px, abs(d - r));
}

// wave is a thin circle between the line (r = 0) and the edge (r = 1).
float wave(float d, float r, float px) {
    return line(d, LINE + r * (0.985 - LINE), px) * (1.0 - r) * step(0.001, r) * 0.6;
}

float segment(vec2 p, vec2 a, vec2 b) {
    vec2 ab = b - a;
    return length(p - a - ab * clamp(dot(p - a, ab) / dot(ab, ab), 0.0, 1.0));
}

float shieldShape(vec2 p) {
    p.x = abs(p.x);
    float side = p.y > 0.06 ? p.x - 0.225 : length(vec2(p.x + 0.215, p.y - 0.06)) - 0.44;
    float top = (p.y - 0.29 + 0.32 * p.x) * 0.952;
    return max(side, top);
}

// checkMark draws from its short arm to its long one as amount goes from 0 to 1.
float checkMark(vec2 p, float amount) {
    vec2 a = vec2(-0.095, 0.005);
    vec2 b = vec2(-0.025, -0.07);
    vec2 c = vec2(0.105, 0.085);
    float d = segment(p, a, mix(a, b, clamp(amount * 3.0, 0.02, 1.0)));
    if (amount > 0.333) {
        d = min(d, segment(p, b, mix(b, c, (amount - 0.333) * 1.5)));
    }
    return d - 0.021;
}

void main() {
    vec2 size = vec2(bounds[2] - bounds[0], bounds[3] - bounds[1]);
    vec2 center = vec2((bounds[0] + bounds[2]) * 0.5, frame.y - (bounds[1] + bounds[3]) * 0.5);
    float unit = 0.5 * min(size.x, size.y);
    vec2 uv = (gl_FragCoord.xy - center) / unit;
    float d = length(uv);
    float px = 1.0 / unit;

    vec3 back = vec3(backR, backG, backB);
    vec3 front = vec3(frontR, frontG, frontB);

    // The disc: the front colour covers the back colour from the centre outwards.
    float edge = DISC * scale;
    float disc = 1.0 - smoothstep(edge - px, edge + px, d);
    float reach = cover * (edge + 3.0 * px);
    vec3 face = mix(back, front, 1.0 - smoothstep(reach - 2.0 * px, reach, d));

    // The shield, with the check mark cut out of it.
    if (shield > 0.0) {
        vec2 p = uv / shieldScale;
        float soft = px / shieldScale;
        float shape = 1.0 - smoothstep(-soft, soft, shieldShape(p));
        if (check > 0.0) {
            shape *= smoothstep(-soft, soft, checkMark(p, check));
        }
        face = mix(face, vec3(0.94), shape * shield);
    }

    // The line: the front colour runs clockwise from the top over a dim track.
    float breath = 0.5 - 0.5 * cos(time * 1.5);
    float angle = atan(uv.x, uv.y);
    angle = angle < 0.0 ? angle + TAU : angle;
    float drawn = cover >= 1.0 ? 1.0 : step(angle, cover * TAU);
    float strength = min(0.40 + 0.35 * breath + 0.6 * bright, 1.0);
    float rim = line(d, LINE, px);
    vec3 col = mix(back, front, drawn);
    float a = rim * mix(0.40, strength, drawn);

    // A dot leads the line while it moves.
    if (cover > 0.0 && cover < 1.0) {
        vec2 head = LINE * vec2(sin(cover * TAU), cos(cover * TAU));
        float dot = 1.0 - smoothstep(0.024 - px, 0.024 + px, length(uv - head));
        col = mix(col, front, dot);
        a = max(a, dot);
    }

    float waves = max(wave(d, ripple0, px), max(wave(d, ripple1, px), wave(d, ripple2, px)));
    waves = max(waves, wave(d, pull, px));
    col = mix(col, mix(back, front, cover), step(a, waves) * step(0.001, waves));
    a = max(a, waves);

    gl_FragColor = vec4(mix(col, face, disc), max(disc, a));
}
`

// StatusRing is the large flat circle. Its colour spreads from the centre when protection
// starts and drains back when it stops. While protection is on the thin line around it
// breathes, and a second line moves outwards for each blocked click. A plain circle sits
// behind the shader, so the status still shows if the graphics driver cannot run it.
type StatusRing struct {
	widget.BaseWidget

	// OnTextAlpha is told how visible the text inside the circle should be. The text
	// makes room for the shield when protection starts.
	OnTextAlpha func(float32)

	disc   *canvas.Circle
	shader *canvas.Shader

	state    RingState
	progress float32 // 0 is stopped, 1 is active
	failed   float32
	intro    float32 // position in the shield sequence, 1 when it is over
	pop      float32 // size of the shield
	check    float32
	shield   float32 // how visible the shield is
	text     float32 // how visible the text is
	pull     float32 // inward wave, 0 when there is none
	ripples  [3]float32
	next     int

	anim    *fyne.Animation
	running bool
	visible bool
	last    time.Time
}

// NewStatusRing creates a ring in the stopped state.
func NewStatusRing() *StatusRing {
	es := "#version 100\n#ifdef GL_FRAGMENT_PRECISION_HIGH\nprecision highp float;\n#else\nprecision mediump float;\n#endif\n"
	r := &StatusRing{
		disc:    canvas.NewCircle(style.Red),
		shader:  canvas.NewShader("click-guardian-ring", []byte("#version 110\n"+ringShader), []byte(es+ringShader)),
		visible: true,
		intro:   1,
		pop:     1,
		text:    1,
	}
	r.shader.Uniforms = map[string]float32{}
	r.anim = &fyne.Animation{
		Duration:    time.Second,
		Curve:       fyne.AnimationLinear,
		RepeatCount: fyne.AnimationRepeatForever,
		Tick:        func(float32) { r.tick(time.Now()) },
	}
	r.publish(0)
	r.ExtendBaseWidget(r)
	return r
}

// SetState plays the change to a new state. A change that is still playing turns around
// from where it is.
func (r *StatusRing) SetState(s RingState) {
	if s == r.state {
		return
	}
	was := r.state
	r.state = s
	if s == RingActive {
		r.intro, r.check, r.pull = 0, 0, 0
		r.shader.Uniforms["time"] = 0 // breathing starts from its dimmest point
	} else {
		r.intro = 1
		if was == RingActive && s == RingStopped {
			r.pull = 1
		}
	}
	r.wake()
}

// Ripple sends one wave outwards.
func (r *StatusRing) Ripple() {
	if !style.Motion() || !r.visible {
		return
	}
	r.ripples[r.next] = 0.002
	r.next = (r.next + 1) % len(r.ripples)
	r.wake()
}

// SetVisible stops all drawing work while the window is hidden.
func (r *StatusRing) SetVisible(v bool) {
	r.visible = v
	r.wake()
}

func (r *StatusRing) targets() (progress, failed float32) {
	switch r.state {
	case RingActive:
		return 1, 0
	case RingFailed:
		return 0, 1
	}
	return 0, 0
}

func (r *StatusRing) wake() {
	if !r.visible || !style.Motion() {
		r.settle()
		return
	}
	style.Moving(shieldTime + rippleTime) // the longest there is
	if !r.running {
		r.running = true
		r.last = time.Now()
		r.anim.Start()
	}
}

// settle stops the animation and goes straight to the end of every change.
func (r *StatusRing) settle() {
	r.halt()
	r.progress, r.failed = r.targets()
	r.intro, r.pop, r.check, r.shield, r.pull = 1, 1, 0, 0, 0
	r.ripples = [3]float32{}
	r.setText(1)
	r.publish(0)
}

func (r *StatusRing) halt() {
	if r.running {
		r.running = false
		r.anim.Stop()
	}
}

func (r *StatusRing) setText(alpha float32) {
	if alpha == r.text {
		return
	}
	r.text = alpha
	if r.OnTextAlpha != nil {
		r.OnTextAlpha(alpha)
	}
}

func (r *StatusRing) moving() bool {
	progress, failed := r.targets()
	return r.progress != progress || r.failed != failed || r.intro < 1 || r.shield > 0 ||
		r.text < 1 || r.pull > 0 || r.ripples != [3]float32{}
}

func (r *StatusRing) tick(now time.Time) {
	moving := r.moving()
	step := now.Sub(r.last)
	if !moving && step < idleFrame {
		return
	}
	r.last = now
	r.advance(min(step, 100*time.Millisecond)) // a longer gap means drawing was paused
	r.publish(step)

	if !moving && r.state != RingActive {
		r.halt() // nothing moves in these states, so stop using the GPU
	}
}

func (r *StatusRing) advance(step time.Duration) {
	part := func(d time.Duration) float32 { return float32(step) / float32(d) }

	target, failed := r.targets()
	if r.progress < target {
		if r.progress = min(r.progress+part(startTime), 1); r.progress == 1 {
			r.ripples[r.next] = 0.002 // the line has closed
			r.next = (r.next + 1) % len(r.ripples)
		}
	} else if r.progress > target {
		r.progress = max(r.progress-part(stopTime), 0)
	}
	r.failed = approach(r.failed, failed, 8, step)

	if r.intro < 1 {
		r.intro = min(r.intro+part(shieldTime), 1)
		r.pop = 0.55 + 0.45*overshoot(span(r.intro, 0.06, 0.32))
		r.check = smooth(span(r.intro, 0.30, 0.50))
	}
	shield, text := float32(0), float32(1)
	if r.intro > 0.06 && r.intro < 0.74 {
		shield = 1
	}
	if r.intro < 0.80 {
		text = 0
	}
	r.shield = approach(r.shield, shield, 16, step)
	r.setText(approach(r.text, text, 16, step))

	if r.pull > 0 {
		if r.pull -= part(stopTime); r.pull < 0.002 {
			r.pull = 0
		}
	}
	for i, p := range r.ripples {
		if p > 0 {
			if p += part(rippleTime); p >= 1 {
				p = 0
			}
			r.ripples[i] = p
		}
	}
}

// span maps v from the range lo to hi onto 0 to 1.
func span(v, lo, hi float32) float32 { return max(0, min(1, (v-lo)/(hi-lo))) }

// smooth starts and ends gently.
func smooth(t float32) float32 { return t * t * (3 - 2*t) }

// overshoot goes slightly past 1 before it settles there.
func overshoot(t float32) float32 {
	t--
	return 1 + 2.7*t*t*t + 1.7*t*t
}

func approach(v, target, rate float32, step time.Duration) float32 {
	v += (target - v) * float32(1-math.Exp(-step.Seconds()*float64(rate)))
	if math.Abs(float64(target-v)) < 0.004 {
		return target
	}
	return v
}

func (r *StatusRing) publish(step time.Duration) {
	u := r.shader.Uniforms
	u["time"] += float32(step.Seconds())
	setColor := func(name string, c color.NRGBA) {
		u[name+"R"], u[name+"G"], u[name+"B"] = float32(c.R)/255, float32(c.G)/255, float32(c.B)/255
	}
	back := style.Mix(style.Red, style.Amber, r.failed)
	setColor("back", back)
	setColor("front", style.Green)

	cover := smooth(r.progress)
	bump := func(t float32) float32 { return float32(math.Sin(math.Pi * float64(t))) }
	u["cover"] = cover
	u["scale"] = 1 - 0.05*bump(r.progress) + 0.02*bump(span(r.intro, 0.46, 0.66))
	u["bright"] = 1 - smooth(span(r.intro, 0.5, 1))
	u["shield"], u["shieldScale"], u["check"] = r.shield, r.pop, r.check
	u["pull"] = r.pull * r.pull
	for i, name := range []string{"ripple0", "ripple1", "ripple2"} {
		p := r.ripples[i]
		u[name] = p * (2 - p) // starts fast, then slows down
	}
	r.disc.FillColor = style.Mix(back, style.Green, cover)
	r.shader.Refresh()
}

func (r *StatusRing) MinSize() fyne.Size { return fyne.NewSquareSize(ringSize) }

func (r *StatusRing) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(&fyne.Container{
		Layout:  ringLayout{},
		Objects: []fyne.CanvasObject{r.disc, r.shader},
	})
}

type ringLayout struct{}

func (ringLayout) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSquareSize(ringSize) }

func (ringLayout) Layout(o []fyne.CanvasObject, size fyne.Size) {
	side := min(size.Width, size.Height)
	disc := side * ringRadius * 0.92 // small enough to stay covered when the shader's disc shrinks
	o[0].Resize(fyne.NewSquareSize(disc))
	o[0].Move(fyne.NewPos((size.Width-disc)/2, (size.Height-disc)/2))
	o[1].Resize(size)
	o[1].Move(fyne.NewPos(0, 0))
}
