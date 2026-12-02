package stgio

import (
	"image"
	"path/filepath"
	"testing"
	"time"

	st "github.com/yofu/st/stlib"
)

func writeDropTestInp(t *testing.T, dir, name string, x2 float64) string {
	t.Helper()
	path := filepath.Join(dir, name)
	f := st.NewFrame()
	n1 := f.AddNode(0, 0, 0)
	n2 := f.AddNode(x2, 0, 0)
	sec := f.AddSect(101)
	sec.Name = "H-200"
	f.AddLineElem(-1, []*st.Node{n1, n2}, sec, st.GIRDER)
	if err := f.WriteInp(path); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestGioCanvasFileDropOpen(t *testing.T) {
	h := newUIHarness(t)
	w := h.w
	dir := t.TempDir()
	inpPath := writeDropTestInp(t, dir, "sample_モデル.inp", 4.0)

	// Dropping outside the drawing area (on the left panel) must be ignored.
	outside := image.Pt(max(0, w.ui.panelRect.Min.X+10), w.ui.panelRect.Min.Y+10)
	if w.handleDroppedFiles(outside, []string{inpPath}) {
		t.Fatalf("drop outside canvas (%v, canvas=%v) was accepted", outside, w.ui.canvasRect)
	}
	waitUI(t, w)
	if len(w.frame.Nodes) != 0 {
		t.Fatalf("model opened from drop outside canvas: %d nodes", len(w.frame.Nodes))
	}

	// Dropping inside the drawing area opens the .inp model.
	inside := image.Pt(w.ui.canvasRect.Min.X+20, w.ui.canvasRect.Min.Y+20)
	if !w.handleDroppedFiles(inside, []string{inpPath}) {
		t.Fatalf("drop inside canvas (%v, canvas=%v) was rejected", inside, w.ui.canvasRect)
	}
	waitUI(t, w)
	h.frame()
	if len(w.frame.Nodes) != 2 || len(w.frame.Elems) != 1 {
		t.Fatalf("dropped inp not loaded: nodes=%d elems=%d", len(w.frame.Nodes), len(w.frame.Elems))
	}
	if w.frame.Path != inpPath {
		t.Fatalf("frame.Path = %q, want %q", w.frame.Path, inpPath)
	}
	if w.changed {
		t.Fatal("w.changed should be false right after opening dropped inp")
	}

	// Uppercase .INP extension is also supported, and unsaved changes prompt confirmation.
	upperInp := writeDropTestInp(t, dir, "SECOND.INP", 6.0)
	w.Changed(true)
	if !w.handleDroppedFiles(inside, []string{upperInp}) {
		t.Fatal("drop with unsaved changes was rejected before prompt")
	}
	// Wait for confirmation question and answer "いいえ" (choice 2) -> keep first model.
	deadline := time.Now().Add(2 * time.Second)
	for {
		w.ui.mu.Lock()
		q := w.ui.question
		w.ui.mu.Unlock()
		if q != nil {
			w.answerQuestion(q, 2)
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("unsaved changes confirmation did not appear")
		}
		time.Sleep(5 * time.Millisecond)
	}
	waitUI(t, w)
	if w.frame.Path != inpPath {
		t.Fatalf("declined drop replaced model: got %q want %q", w.frame.Path, inpPath)
	}

	// Drop again and confirm "はい" (choice 1) -> loads SECOND.INP.
	if !w.handleDroppedFiles(inside, []string{upperInp}) {
		t.Fatal("second drop was rejected")
	}
	deadline = time.Now().Add(2 * time.Second)
	for {
		w.ui.mu.Lock()
		q := w.ui.question
		w.ui.mu.Unlock()
		if q != nil {
			w.answerQuestion(q, 1)
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("second confirmation did not appear")
		}
		time.Sleep(5 * time.Millisecond)
	}
	waitUI(t, w)
	if w.frame.Path != upperInp {
		t.Fatalf("confirmed drop did not open %q, got %q", upperInp, w.frame.Path)
	}
	var maxX float64
	for _, n := range w.frame.Nodes {
		if n.Coord[0] > maxX {
			maxX = n.Coord[0]
		}
	}
	if maxX != 6.0 {
		t.Fatalf("max node X = %v, want 6.0", maxX)
	}

	// Dropping while a modal is open must be ignored.
	w.ui.mu.Lock()
	w.ui.modalOpen = true
	w.ui.mu.Unlock()
	if w.handleDroppedFiles(inside, []string{inpPath}) {
		t.Fatal("drop while modal is open should be ignored")
	}
}
