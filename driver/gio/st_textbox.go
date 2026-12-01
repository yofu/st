package stgio

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"math"
	"sort"
	"strings"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget/material"
	st "github.com/yofu/st/stlib"
)

func formatShapeDataLines(sh st.Shape) []string {
	var otp bytes.Buffer
	fmt.Fprintf(&otp, "%s\n", sh.String())
	fmt.Fprintf(&otp, "A   = %10.4f [cm2]\n", sh.A())
	fmt.Fprintf(&otp, "Asx = %10.4f [cm2]\n", sh.Asx())
	fmt.Fprintf(&otp, "Asy = %10.4f [cm2]\n", sh.Asy())
	fmt.Fprintf(&otp, "Ix  = %10.4f [cm4]\n", sh.Ix())
	fmt.Fprintf(&otp, "Iy  = %10.4f [cm4]\n", sh.Iy())
	if an, ok := sh.(st.ANGLE); ok {
		imin := an.Imin()
		cx := an.Cx()
		cy := an.Cy()
		l1 := math.Sqrt(cx*cx + cy*cy)
		l2 := math.Sqrt(an.H*an.H+an.B*an.B) - l1
		l := math.Max(l1, l2)
		fmt.Fprintf(&otp, "Imin= %10.4f [cm4]\n", imin)
		fmt.Fprintf(&otp, "Cx  = %10.4f [cm]\n", cx)
		fmt.Fprintf(&otp, "Cy  = %10.4f [cm]\n", cy)
		if l > 0 {
			fmt.Fprintf(&otp, "Zmin= %10.4f [cm3]\n", imin/l)
		}
	}
	fmt.Fprintf(&otp, "J   = %10.4f [cm4]\n", sh.J())
	fmt.Fprintf(&otp, "Zx  = %10.4f [cm3]\n", sh.Zx())
	fmt.Fprintf(&otp, "Zy  = %10.4f [cm3]", sh.Zy())
	return strings.Split(otp.String(), "\n")
}

func formatSectionDataLines(sec *st.Sect) []string {
	if sec == nil {
		return nil
	}
	lines := strings.Split(strings.TrimRight(sec.InpString(), "\r\n"), "\n")
	if al := sec.Allow; al != nil {
		allowText := strings.TrimRight(al.String(), "\r\n")
		if allowText != "" {
			lines = append(lines, strings.Split(allowText, "\n")...)
		}
	}
	return lines
}

func textBoxHasText(tb *st.TextBox) bool {
	if tb == nil {
		return false
	}
	for _, line := range tb.Text() {
		if line != "" {
			return true
		}
	}
	return false
}

func defaultTextBoxFontSize(name string) int {
	if name == "PAGETITLE" {
		return 16
	}
	return 12
}

func (stw *Window) canvasScale() float64 {
	if stw.dpiScale > 1.0 {
		return stw.dpiScale
	}
	return 1.0
}

func (stw *Window) defaultTextBoxPosition(name string) (float64, float64) {
	_, h := stw.GetCanvasSize()
	ch := float64(h)
	scale := stw.canvasScale()
	ls := 18.0 * scale
	switch name {
	case "PAGETITLE":
		return 30.0 * scale, ch - 30.0*scale
	case "TITLE":
		return 30.0 * scale, ch - 80.0*scale
	case "TEXT":
		return 120.0 * scale, 65.0 * scale
	case "DATA":
		return 30.0 * scale, 120.0 * scale
	case "INPUTFILE":
		return 30.0 * scale, 120.0*scale + ls*2
	case "OUTPUTFILE":
		return 30.0 * scale, 120.0*scale + ls*3
	case "VIEWPOINT":
		return 30.0 * scale, 120.0*scale + ls*4
	case "LAP":
		return 30.0 * scale, ch - 30.0*scale
	case "SECTION":
		return 12.0 * scale, 150.0 * scale
	case "SHAPE":
		return 12.0 * scale, 200.0 * scale
	default:
		return 30.0 * scale, math.Max(30.0*scale, ch-30.0*scale-30.0*scale*float64(len(stw.textBox)))
	}
}

func (stw *Window) desktopTextBox(name string) *st.TextBox {
	if box := stw.textBox[name]; box != nil {
		return box
	}
	box := st.NewTextBox(&viewerFont{size: defaultTextBoxFontSize(name)})
	x, y := stw.defaultTextBoxPosition(name)
	box.SetPosition(x, y)
	stw.textBox[name] = box
	if stw.textBoxDefaults == nil {
		stw.textBoxDefaults = make(map[string][2]float64)
	}
	stw.textBoxDefaults[name] = [2]float64{x, y}
	return box
}

func (stw *Window) updateDefaultTextBoxPositions() {
	if stw.viewer != nil || len(stw.textBoxDefaults) == 0 {
		return
	}
	for name, prev := range stw.textBoxDefaults {
		tb := stw.textBox[name]
		if tb == nil {
			continue
		}
		x, y := tb.Position()
		if math.Abs(x-prev[0]) > 1e-6 || math.Abs(y-prev[1]) > 1e-6 {
			continue
		}
		nx, ny := stw.defaultTextBoxPosition(name)
		tb.SetPosition(nx, ny)
		stw.textBoxDefaults[name] = [2]float64{nx, ny}
	}
}

func (stw *Window) ShapeData(sh st.Shape) {
	delete(stw.overlayWidths, "SHAPE")
	if sh == nil {
		stw.shapeData = nil
		if tb := stw.textBox["SHAPE"]; tb != nil {
			tb.Clear()
			tb.Hide()
		}
		stw.sceneDirty.Store(true)
		return
	}
	lines := formatShapeDataLines(sh)
	stw.shapeData = sh
	tb := stw.TextBox("SHAPE")
	tb.SetText(lines)
	tb.ScrollToTop()
	tb.Show()
	stw.sceneDirty.Store(true)
}

func (stw *Window) SectionData(sec *st.Sect) {
	delete(stw.overlayWidths, "SECTION")
	if sec == nil {
		if tb := stw.textBox["SECTION"]; tb != nil {
			tb.Clear()
			tb.Hide()
		}
		stw.sceneDirty.Store(true)
		return
	}
	if stw.viewer != nil {
		text := strings.TrimSpace(sec.InpString())
		box := stw.TextBox("SECTION")
		box.SetText(strings.Split(text, "\n"))
		box.Show()
		stw.History(text)
		return
	}
	tb := stw.TextBox("SECTION")
	tb.SetText(formatSectionDataLines(sec))
	tb.ScrollToTop()
	tb.Show()
	stw.sceneDirty.Store(true)
}

func (stw *Window) TextBox(name string) *st.TextBox {
	if stw.viewer != nil {
		return stw.viewerTextBox(name)
	}
	return stw.desktopTextBox(name)
}

func (stw *Window) TextBoxes() []*st.TextBox {
	names := make([]string, 0, len(stw.textBox))
	for name := range stw.textBox {
		names = append(names, name)
	}
	sort.Strings(names)
	rtn := make([]*st.TextBox, len(names))
	for i, name := range names {
		rtn[i] = stw.textBox[name]
	}
	return rtn
}

func (stw *Window) SetTextboxPosition() {
	stw.updateDefaultTextBoxPositions()
}

type measuredTextLine struct {
	text string
	dims layout.Dimensions
	call op.CallOp
}

func (stw *Window) measureTextBoxLines(gtx layout.Context, lines []string, fontSize unit.Sp, fg color.NRGBA) ([]measuredTextLine, int, int) {
	out := make([]measuredTextLine, len(lines))
	maxW := 0
	lineH := max(gtx.Sp(fontSize)*13/10, 1)
	lineCtx := gtx
	lineCtx.Constraints = layout.Constraints{Max: image.Pt(100000, 100000)}
	for i, line := range lines {
		if line == "" {
			out[i] = measuredTextLine{text: line}
			continue
		}
		label := material.Body2(stw.Theme, line)
		label.TextSize = fontSize
		label.Color = fg
		macro := op.Record(gtx.Ops)
		dims := label.Layout(lineCtx)
		call := macro.Stop()
		out[i] = measuredTextLine{text: line, dims: dims, call: call}
		if dims.Size.X > maxW {
			maxW = dims.Size.X
		}
		if h := dims.Size.Y + gtx.Dp(2); h > lineH {
			lineH = h
		}
	}
	return out, maxW, lineH
}

func (stw *Window) textBoxColor(tb *st.TextBox) color.NRGBA {
	col := stw.frame.Show.CanvasFontColor
	if tb != nil && tb.Font != nil && tb.Font.Color() != 0 {
		col = tb.Font.Color()
	}
	lis := st.IntColorList(stw.contrastColor(col))
	return color.NRGBA{R: uint8(lis[0]), G: uint8(lis[1]), B: uint8(lis[2]), A: 0xff}
}

func (stw *Window) drawCanvasTextBoxes(gtx layout.Context) {
	if stw.textBoxRects == nil {
		stw.textBoxRects = make(map[string]image.Rectangle)
	} else {
		clear(stw.textBoxRects)
	}
	if stw.frame == nil || stw.viewer != nil || len(stw.textBox) == 0 {
		return
	}
	stw.TextOrientation(0)
	stw.TextAlignment(st.SOUTH_WEST)

	names := make([]string, 0, len(stw.textBox))
	for name := range stw.textBox {
		if name == "SECTION" || name == "SHAPE" {
			continue
		}
		names = append(names, name)
	}
	sort.Strings(names)
	sx, sy, _, clipH := st.GetClipCoord(stw)
	for _, name := range names {
		tb := stw.textBox[name]
		if tb == nil || tb.IsHidden(stw.frame.Show) || !textBoxHasText(tb) {
			continue
		}
		fontSize := unit.Sp(tb.Font.Size())
		if fontSize <= 0 {
			fontSize = unit.Sp(12)
		}
		fg := stw.textBoxColor(tb)
		measured, maxW, lineH := stw.measureTextBoxLines(gtx, tb.Text(), fontSize, fg)
		x, y := tb.Position()
		ox := int(math.Round(sx + x))
		oy := int(math.Round(sy + clipH - y))
		curY := oy
		for _, m := range measured {
			if m.text != "" {
				off := op.Offset(image.Pt(ox, curY)).Push(gtx.Ops)
				m.call.Add(gtx.Ops)
				off.Pop()
			}
			curY += lineH
		}
		stw.textBoxRects[name] = image.Rect(ox, oy, ox+maxW, curY)
	}

	stw.drawBottomLeftOverlays(gtx)
}

type overlayCardSpec struct {
	name      string
	tb        *st.TextBox
	shape     st.Shape
	measured  []measuredTextLine
	lineH     int
	diagramH  int
	cardW     int
	cardH     int
	totalRows int
	shownRows int
	scrolled  bool
}

func (stw *Window) buildOverlayCard(gtx layout.Context, name string, tb *st.TextBox, sh st.Shape, fg color.NRGBA, margin, padX, padY int) overlayCardSpec {
	fontSize := unit.Sp(tb.Font.Size())
	if fontSize <= 0 {
		fontSize = unit.Sp(12)
	}
	lines := tb.Text()
	measured, maxW, lineH := stw.measureTextBoxLines(gtx, lines, fontSize, fg)
	totalRows := tb.Linage()
	if totalRows < len(lines) {
		totalRows = len(lines)
	}
	scrolled := len(lines) < totalRows

	diagramH := 0
	if sh != nil && len(sh.Vertices()) > 0 {
		diagramH = gtx.Dp(84)
		if minW := gtx.Dp(180); maxW < minW {
			maxW = minW
		}
	}
	if stw.overlayWidths == nil {
		stw.overlayWidths = make(map[string]int)
	}
	if prevW := stw.overlayWidths[name]; prevW > maxW {
		maxW = prevW
	} else {
		stw.overlayWidths[name] = maxW
	}

	availW := max(stw.canvasSize.X-2*margin, 1)
	maxCardW := min(availW, max(gtx.Dp(620), stw.canvasSize.X*3/5))
	cardW := min(maxW+2*padX, maxCardW)
	if minCardW := min(gtx.Dp(180), availW); cardW < minCardW {
		cardW = minCardW
	}

	availH := max(stw.canvasSize.Y-2*margin, 1)
	maxCardH := min(availH, max(stw.canvasSize.Y*55/100, gtx.Dp(160)))
	diagramBlock := 0
	if diagramH > 0 {
		diagramBlock = diagramH + gtx.Dp(6)
	}
	// Size card height from totalRows (not remaining scrolled lines) so the
	// translucent frame never shrinks while scrolling.
	contentH := diagramBlock + totalRows*lineH
	cardH := contentH + 2*padY
	if cardH > maxCardH {
		cardH = maxCardH
	}
	if contentH+2*padY > maxCardH {
		cardW = min(cardW+gtx.Dp(6), maxCardW)
	}
	innerTextH := max(cardH-2*padY-diagramBlock, lineH)
	shownRows := innerTextH / lineH
	if shownRows < 1 {
		shownRows = 1
	}
	if shownRows > totalRows {
		shownRows = totalRows
	}
	return overlayCardSpec{
		name:      name,
		tb:        tb,
		shape:     sh,
		measured:  measured,
		lineH:     lineH,
		diagramH:  diagramH,
		cardW:     cardW,
		cardH:     cardH,
		totalRows: totalRows,
		shownRows: shownRows,
		scrolled:  scrolled,
	}
}

func (stw *Window) drawBottomLeftOverlays(gtx layout.Context) {
	var shapeTB, secTB *st.TextBox
	if tb := stw.textBox["SHAPE"]; tb != nil && !tb.IsHidden(stw.frame.Show) && textBoxHasText(tb) {
		shapeTB = tb
	}
	if tb := stw.textBox["SECTION"]; tb != nil && !tb.IsHidden(stw.frame.Show) && textBoxHasText(tb) {
		secTB = tb
	}
	if shapeTB == nil && secTB == nil {
		return
	}

	margin := gtx.Dp(12)
	padX := gtx.Dp(10)
	padY := gtx.Dp(8)
	gap := gtx.Dp(10)

	bg := color.NRGBA{R: 255, G: 255, B: 255, A: 228}
	border := color.NRGBA{R: 190, G: 190, B: 190, A: 255}
	fg := color.NRGBA{R: 20, G: 20, B: 20, A: 255}
	scrollTrack := color.NRGBA{R: 215, G: 215, B: 215, A: 200}
	scrollThumb := color.NRGBA{R: 120, G: 120, B: 120, A: 220}
	if stw.canvasDark {
		bg = color.NRGBA{R: 18, G: 18, B: 18, A: 228}
		border = color.NRGBA{R: 84, G: 84, B: 84, A: 255}
		fg = color.NRGBA{R: 238, G: 238, B: 238, A: 255}
		scrollTrack = color.NRGBA{R: 55, G: 55, B: 55, A: 200}
		scrollThumb = color.NRGBA{R: 165, G: 165, B: 165, A: 220}
	}

	w, h := stw.canvasSize.X, stw.canvasSize.Y
	left := margin
	bottom := h - margin

	var secRect image.Rectangle
	if secTB != nil {
		spec := stw.buildOverlayCard(gtx, "SECTION", secTB, nil, fg, margin, padX, padY)
		x0 := left
		y0 := max(margin, bottom-spec.cardH)
		secRect = image.Rect(x0, y0, min(w-margin, x0+spec.cardW), min(h-margin, y0+spec.cardH))
		stw.drawOverlayCard(gtx, spec, secRect, padX, padY, bg, border, fg, scrollTrack, scrollThumb)
		left = secRect.Max.X + gap
	}

	if shapeTB != nil {
		spec := stw.buildOverlayCard(gtx, "SHAPE", shapeTB, stw.shapeData, fg, margin, padX, padY)
		x0 := left
		y0 := max(margin, bottom-spec.cardH)
		if secTB != nil && x0+spec.cardW > w-margin {
			// Narrow canvas: stack SHAPE above SECTION along the left edge.
			x0 = margin
			bottom = secRect.Min.Y - gap
			y0 = max(margin, bottom-spec.cardH)
			maxH := max(bottom-margin, 1)
			if spec.cardH > maxH {
				spec.cardH = maxH
				y0 = margin
			}
		}
		shapeRect := image.Rect(x0, y0, min(w-margin, x0+spec.cardW), min(h-margin, y0+spec.cardH))
		stw.drawOverlayCard(gtx, spec, shapeRect, padX, padY, bg, border, fg, scrollTrack, scrollThumb)
	}
}

func (stw *Window) drawOverlayCard(
	gtx layout.Context,
	spec overlayCardSpec,
	rect image.Rectangle,
	padX, padY int,
	bg, border, fg, scrollTrack, scrollThumb color.NRGBA,
) {
	if rect.Empty() {
		return
	}
	stw.textBoxRects[spec.name] = rect
	// Keep TextBox.Position synchronized in bottom-up canvas coordinates.
	spec.tb.SetPosition(float64(rect.Min.X+padX), float64(stw.canvasSize.Y-(rect.Min.Y+padY)))

	// Card background and crisp 1dp border.
	paint.FillShape(gtx.Ops, bg, clip.Rect(rect).Op())
	bw := float32(max(gtx.Dp(1), 1))
	var bpath clip.Path
	bpath.Begin(gtx.Ops)
	bpath.MoveTo(f32.Pt(float32(rect.Min.X), float32(rect.Min.Y)))
	bpath.LineTo(f32.Pt(float32(rect.Max.X), float32(rect.Min.Y)))
	bpath.LineTo(f32.Pt(float32(rect.Max.X), float32(rect.Max.Y)))
	bpath.LineTo(f32.Pt(float32(rect.Min.X), float32(rect.Max.Y)))
	bpath.Close()
	paint.FillShape(gtx.Ops, border, clip.Stroke{Path: bpath.End(), Width: bw}.Op())

	inner := image.Rect(rect.Min.X+padX, rect.Min.Y+padY, max(rect.Min.X+padX, rect.Max.X-padX), max(rect.Min.Y+padY, rect.Max.Y-padY))
	if inner.Empty() {
		return
	}
	stack := clip.Rect(inner).Push(gtx.Ops)
	curY := inner.Min.Y
	if spec.diagramH > 0 && spec.shape != nil {
		diagRect := image.Rect(inner.Min.X, curY, inner.Max.X, min(inner.Max.Y, curY+spec.diagramH))
		drawShapeDiagram(gtx, diagRect, spec.shape, fg)
		curY += spec.diagramH + gtx.Dp(6)
	}
	for _, m := range spec.measured {
		if curY+spec.lineH > inner.Max.Y+gtx.Dp(2) {
			break
		}
		if m.text != "" {
			off := op.Offset(image.Pt(inner.Min.X, curY)).Push(gtx.Ops)
			m.call.Add(gtx.Ops)
			off.Pop()
		}
		curY += spec.lineH
	}
	stack.Pop()

	// Draw subtle right-edge scrollbar when content overflows or is scrolled.
	truncated := len(spec.measured) > spec.shownRows
	if (truncated || spec.scrolled) && spec.totalRows > 0 {
		barW := max(gtx.Dp(3), 2)
		barInset := max(gtx.Dp(3), 2)
		track := image.Rect(rect.Max.X-barInset-barW, rect.Min.Y+padY, rect.Max.X-barInset, rect.Max.Y-padY)
		if track.Dy() > barW*2 {
			paint.FillShape(gtx.Ops, scrollTrack, clip.Rect(track).Op())
			offset := max(spec.totalRows-len(spec.measured), 0)
			visible := min(spec.shownRows, spec.totalRows)
			thumbH := max(track.Dy()*visible/spec.totalRows, gtx.Dp(12))
			if thumbH > track.Dy() {
				thumbH = track.Dy()
			}
			maxOffset := max(spec.totalRows-visible, 1)
			thumbY := track.Min.Y + (track.Dy()-thumbH)*min(offset, maxOffset)/maxOffset
			thumb := image.Rect(track.Min.X, thumbY, track.Max.X, min(track.Max.Y, thumbY+thumbH))
			paint.FillShape(gtx.Ops, scrollThumb, clip.Rect(thumb).Op())
		}
	}
}

func drawShapeDiagram(gtx layout.Context, rect image.Rectangle, sh st.Shape, fg color.NRGBA) {
	if rect.Empty() || sh == nil {
		return
	}
	verts := sh.Vertices()
	if len(verts) == 0 {
		return
	}
	minX, maxX := math.Inf(1), math.Inf(-1)
	minY, maxY := math.Inf(1), math.Inf(-1)
	count := 0
	for _, v := range verts {
		if len(v) < 2 {
			continue
		}
		if v[0] < minX {
			minX = v[0]
		}
		if v[0] > maxX {
			maxX = v[0]
		}
		if v[1] < minY {
			minY = v[1]
		}
		if v[1] > maxY {
			maxY = v[1]
		}
		count++
	}
	if count < 2 {
		return
	}
	spanX := maxX - minX
	spanY := maxY - minY
	if spanX <= 0 && spanY <= 0 {
		return
	}
	pad := float64(gtx.Dp(4))
	availW := math.Max(float64(rect.Dx())-2*pad, 1)
	availH := math.Max(float64(rect.Dy())-2*pad, 1)
	var scale float64
	switch {
	case spanX > 0 && spanY > 0:
		scale = math.Min(availW/spanX, availH/spanY)
	case spanX > 0:
		scale = availW / spanX
	default:
		scale = availH / spanY
	}
	midX := 0.5 * (minX + maxX)
	midY := 0.5 * (minY + maxY)
	cx := 0.5 * float64(rect.Min.X+rect.Max.X)
	cy := 0.5 * float64(rect.Min.Y+rect.Max.Y)
	toPt := func(v []float64) f32.Point {
		return f32.Pt(
			float32(cx+(v[0]-midX)*scale),
			float32(cy-(v[1]-midY)*scale),
		)
	}
	strokeW := float32(math.Max(1.5, float64(gtx.Metric.PxPerDp)))
	var contour [][]float64
	flush := func() {
		if len(contour) < 2 {
			contour = contour[:0]
			return
		}
		var path clip.Path
		path.Begin(gtx.Ops)
		path.MoveTo(toPt(contour[0]))
		for _, v := range contour[1:] {
			path.LineTo(toPt(v))
		}
		path.Close()
		paint.FillShape(gtx.Ops, fg, clip.Stroke{Path: path.End(), Width: strokeW}.Op())
		contour = contour[:0]
	}
	for _, v := range verts {
		if len(v) < 2 {
			flush()
			continue
		}
		contour = append(contour, v)
	}
	flush()
}

func (stw *Window) scrollTextBoxAt(pos f32.Point, scrollY float32) bool {
	if stw.frame == nil || stw.viewer != nil || scrollY == 0 {
		return false
	}
	pt := image.Pt(int(math.Round(float64(pos.X))), int(math.Round(float64(pos.Y))))
	// Prioritize bottom-right info cards, then other textboxes in deterministic order.
	candidates := make([]string, 0, len(stw.textBox))
	for _, priority := range []string{"SHAPE", "SECTION"} {
		if _, ok := stw.textBox[priority]; ok {
			candidates = append(candidates, priority)
		}
	}
	others := make([]string, 0, len(stw.textBox))
	for name := range stw.textBox {
		if name == "SHAPE" || name == "SECTION" {
			continue
		}
		others = append(others, name)
	}
	sort.Strings(others)
	candidates = append(candidates, others...)

	_, h := stw.GetCanvasSize()
	for _, name := range candidates {
		tb := stw.textBox[name]
		if tb == nil || tb.IsHidden(stw.frame.Show) || !textBoxHasText(tb) {
			continue
		}
		hit := false
		if rect, ok := stw.textBoxRects[name]; ok && !rect.Empty() {
			hit = pt.In(rect)
		} else {
			hit = tb.Contains(float64(pos.X), float64(h)-float64(pos.Y))
		}
		if !hit {
			continue
		}
		if scrollY < 0 {
			tb.ScrollUp(1)
		} else {
			tb.ScrollDown(1)
		}
		stw.sceneDirty.Store(true)
		return true
	}
	return false
}
