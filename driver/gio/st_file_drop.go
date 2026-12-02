package stgio

import (
	"image"
	"os"
	"path/filepath"
	"strings"
)

func (w *Window) handleDroppedFiles(pt image.Point, paths []string) bool {
	if w.viewer != nil || len(paths) == 0 {
		return false
	}
	w.ui.mu.Lock()
	blocked := w.ui.question != nil || w.ui.modalOpen
	rect := w.ui.dropCanvasRect
	w.ui.mu.Unlock()
	if blocked {
		return false
	}
	if !rect.Empty() && !pt.In(rect) {
		return false
	}

	var modelPath string
	var readPaths []string
	for _, raw := range paths {
		p := strings.TrimSpace(raw)
		if p == "" {
			continue
		}
		if info, err := os.Stat(p); err == nil && info.IsDir() {
			continue
		}
		switch strings.ToLower(filepath.Ext(p)) {
		case ".inp", ".dxf":
			if modelPath == "" {
				modelPath = p
			}
		default:
			readPaths = append(readPaths, p)
		}
	}
	if modelPath == "" && len(readPaths) == 0 {
		return false
	}

	w.enqueueInterrupting(func() {
		if modelPath != "" {
			beforeFrame := w.frame
			beforePath := ""
			if beforeFrame != nil {
				beforePath = beforeFrame.Path
			}
			w.applyChosenFile("Open", modelPath, true)
			// Skip supplemental reads if opening was cancelled or failed.
			if w.frame == nil || (w.frame == beforeFrame && w.frame.Path == beforePath && !strings.EqualFold(beforePath, modelPath)) {
				return
			}
		}
		if w.frame != nil {
			for _, p := range readPaths {
				w.applyChosenFile("Read", p, true)
			}
		}
	})
	w.QueueRedrawAll()
	return true
}
