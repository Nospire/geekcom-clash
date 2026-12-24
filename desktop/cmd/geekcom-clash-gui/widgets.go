package main

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// ── toggleSwitch — скользящий тумблер как в макете ──
type toggleSwitch struct {
	widget.BaseWidget
	On    bool
	OnTap func()
}

func newToggleSwitch() *toggleSwitch {
	t := &toggleSwitch{}
	t.ExtendBaseWidget(t)
	return t
}

func (t *toggleSwitch) Tapped(_ *fyne.PointEvent) {
	if t.OnTap != nil {
		t.OnTap()
	}
}

func (t *toggleSwitch) MinSize() fyne.Size { return fyne.NewSize(56, 30) }

func (t *toggleSwitch) CreateRenderer() fyne.WidgetRenderer {
	track := canvas.NewRectangle(cBorder)
	track.CornerRadius = 15
	thumb := canvas.NewCircle(color.White)
	return &toggleRenderer{t: t, track: track, thumb: thumb}
}

type toggleRenderer struct {
	t     *toggleSwitch
	track *canvas.Rectangle
	thumb *canvas.Circle
}

func (r *toggleRenderer) Layout(s fyne.Size) {
	r.track.Resize(s)
	d := s.Height - 8
	r.thumb.Resize(fyne.NewSize(d, d))
	x := float32(4)
	if r.t.On {
		x = s.Width - d - 4
	}
	r.thumb.Move(fyne.NewPos(x, 4))
}
func (r *toggleRenderer) MinSize() fyne.Size { return fyne.NewSize(56, 30) }
func (r *toggleRenderer) Refresh() {
	if r.t.On {
		r.track.FillColor = cAccent
	} else {
		r.track.FillColor = cBorder
	}
	r.track.Refresh()
	r.Layout(r.t.Size())
	canvas.Refresh(r.t)
}
func (r *toggleRenderer) Objects() []fyne.CanvasObject { return []fyne.CanvasObject{r.track, r.thumb} }
func (r *toggleRenderer) Destroy()                     {}

// ── tapCard — кликабельная карточка со скруглённым фоном (строки/сегменты) ──
type tapCard struct {
	widget.BaseWidget
	bg                   *canvas.Rectangle
	content              fyne.CanvasObject
	vertical, horizontal float32
	OnTap                func()
}

func newTapCard(content fyne.CanvasObject, fill color.Color, vertical, horizontal float32) *tapCard {
	c := &tapCard{content: content, vertical: vertical, horizontal: horizontal}
	c.bg = canvas.NewRectangle(fill)
	c.bg.CornerRadius = 10
	c.ExtendBaseWidget(c)
	return c
}

func (c *tapCard) Tapped(_ *fyne.PointEvent) {
	if c.OnTap != nil {
		c.OnTap()
	}
}

func (c *tapCard) SetFill(col color.Color) {
	c.bg.FillColor = col
	c.bg.Refresh()
}

func (c *tapCard) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(container.NewStack(c.bg, pad(c.vertical, c.horizontal, c.content)))
}

// ── segments — one choice out of a few, like the language switch in GDT ──
type segments struct {
	box   fyne.CanvasObject
	cards []*tapCard
	texts []*canvas.Text
}

func newSegments(labels []string, onTap func(int)) *segments {
	s := &segments{}
	grid := container.NewGridWithColumns(len(labels))
	for i, l := range labels {
		t := newText(l, cMuted, 14, true)
		t.Alignment = fyne.TextAlignCenter
		c := newTapCard(t, color.Transparent, 8, 8)
		c.OnTap = func() { onTap(i) }
		s.cards = append(s.cards, c)
		s.texts = append(s.texts, t)
		grid.Add(c)
	}
	frame := canvas.NewRectangle(cBackground)
	frame.CornerRadius = 12
	frame.StrokeColor = cBorder
	frame.StrokeWidth = 1
	s.box = container.NewStack(frame, pad(3, 3, grid))
	return s
}

func (s *segments) Select(active int) {
	for i, c := range s.cards {
		fill, text := color.Color(color.Transparent), cMuted
		if i == active {
			fill, text = cAccent, cText
		}
		c.SetFill(fill)
		s.texts[i].Color = text
		s.texts[i].Refresh()
	}
}
