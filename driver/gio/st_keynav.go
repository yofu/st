package stgio

import (
	"time"

	"gioui.org/io/key"
)

const (
	keyNavTapRotateDeg = 5.0
	keyNavTapPanDp     = 20.0
	keyNavRotateDegSec = 90.0
	keyNavPanDpSec     = 360.0
	keyNavHoldDelay    = 180 * time.Millisecond
	keyNavMaxFrameDt   = 100 * time.Millisecond
	keyNavStaleTimeout = 800 * time.Millisecond
)

type keyNavDir uint8

const (
	keyNavLeft  keyNavDir = 1 << iota // H
	keyNavDown                        // J
	keyNavUp                          // K
	keyNavRight                       // L
)

type keyNavState struct {
	held       keyNavDir
	pan        bool
	holdStart  time.Time
	lastTick   time.Time
	lastEvent  time.Time
	pendingRot [2]float64
	pendingPan [2]float64
}

func keyNavDirFromName(name key.Name) (keyNavDir, bool) {
	switch name {
	case "H":
		return keyNavLeft, true
	case "J":
		return keyNavDown, true
	case "K":
		return keyNavUp, true
	case "L":
		return keyNavRight, true
	default:
		return 0, false
	}
}

func (k *keyNavState) active() bool {
	return k.held != 0 || k.pendingRot[0] != 0 || k.pendingRot[1] != 0 || k.pendingPan[0] != 0 || k.pendingPan[1] != 0
}

func (k *keyNavState) stop() {
	k.held = 0
	k.pan = false
	k.pendingRot = [2]float64{}
	k.pendingPan = [2]float64{}
}

func (k *keyNavState) queueTap(dir keyNavDir, pan bool) {
	if pan {
		if dir&keyNavLeft != 0 {
			k.pendingPan[0] -= keyNavTapPanDp
		}
		if dir&keyNavRight != 0 {
			k.pendingPan[0] += keyNavTapPanDp
		}
		if dir&keyNavDown != 0 {
			k.pendingPan[1] += keyNavTapPanDp
		}
		if dir&keyNavUp != 0 {
			k.pendingPan[1] -= keyNavTapPanDp
		}
		return
	}
	if dir&keyNavLeft != 0 {
		k.pendingRot[1] += keyNavTapRotateDeg
	}
	if dir&keyNavRight != 0 {
		k.pendingRot[1] -= keyNavTapRotateDeg
	}
	if dir&keyNavDown != 0 {
		k.pendingRot[0] += keyNavTapRotateDeg
	}
	if dir&keyNavUp != 0 {
		k.pendingRot[0] -= keyNavTapRotateDeg
	}
}

func (w *Window) handleKeyNavEvent(k key.Event, now time.Time) bool {
	if k.Name == key.NameCtrl && k.State == key.Release {
		w.keyNav.stop()
		return true
	}
	dir, ok := keyNavDirFromName(k.Name)
	if !ok {
		return false
	}
	if k.State == key.Release {
		w.keyNav.held &^= dir
		return true
	}
	if k.State != key.Press || k.Modifiers&key.ModCtrl == 0 {
		return false
	}
	pan := k.Modifiers&key.ModShift != 0
	if w.keyNav.held&dir == 0 {
		// First press: apply an immediate step and start hold tracking.
		if w.keyNav.held == 0 {
			w.keyNav.holdStart = now
			w.keyNav.lastTick = now
		}
		w.keyNav.held |= dir
		w.keyNav.pan = pan
		w.keyNav.lastEvent = now
		w.keyNav.queueTap(dir, pan)
	} else {
		// OS auto-repeat while already held: refresh heartbeat and mode.
		w.keyNav.pan = pan
		w.keyNav.lastEvent = now
		// If a synthetic test sends repeat presses without advancing frame time
		// past the hold threshold, still step once per repeat event.
		if now.Equal(w.keyNav.holdStart) || now.Sub(w.keyNav.holdStart) < keyNavHoldDelay {
			w.keyNav.queueTap(dir, pan)
		}
	}
	w.sceneDirty.Store(true)
	return true
}

func (w *Window) stopKeyNav() {
	w.keyNav.stop()
}

func (w *Window) keyNavActive() bool {
	return w.keyNav.active()
}

func (w *Window) advanceKeyNav(now time.Time) {
	k := &w.keyNav
	if !k.active() {
		return
	}
	if w.frame == nil || w.frame.View == nil {
		k.stop()
		return
	}

	// Reconcile with physical key state on desktop Windows so releasing Ctrl
	// before H/J/K/L or switching window focus stops motion immediately.
	if k.held != 0 && w.window != nil {
		if ctrlDown, shiftDown, dirs, supported := platformKeyNavState(); supported {
			if !ctrlDown || dirs == 0 {
				k.held = 0
			} else {
				k.held &= dirs
				k.pan = shiftDown
				if k.held != 0 {
					k.lastEvent = now
				}
			}
		}
	}

	// Cross-platform guard against missed release events.
	if k.held != 0 && !k.lastEvent.IsZero() && now.Sub(k.lastEvent) > keyNavStaleTimeout {
		k.held = 0
	}

	dRot0, dRot1 := k.pendingRot[0], k.pendingRot[1]
	dPan0, dPan1 := k.pendingPan[0], k.pendingPan[1]
	k.pendingRot = [2]float64{}
	k.pendingPan = [2]float64{}

	if k.held != 0 {
		if !k.holdStart.IsZero() && now.Sub(k.holdStart) >= keyNavHoldDelay {
			dt := now.Sub(k.lastTick)
			if dt < 0 {
				dt = 0
			}
			if dt > keyNavMaxFrameDt {
				dt = keyNavMaxFrameDt
			}
			sec := dt.Seconds()
			if sec > 0 {
				if k.pan {
					step := keyNavPanDpSec * sec
					if k.held&keyNavLeft != 0 {
						dPan0 -= step
					}
					if k.held&keyNavRight != 0 {
						dPan0 += step
					}
					if k.held&keyNavDown != 0 {
						dPan1 += step
					}
					if k.held&keyNavUp != 0 {
						dPan1 -= step
					}
				} else {
					step := keyNavRotateDegSec * sec
					if k.held&keyNavLeft != 0 {
						dRot1 += step
					}
					if k.held&keyNavRight != 0 {
						dRot1 -= step
					}
					if k.held&keyNavDown != 0 {
						dRot0 += step
					}
					if k.held&keyNavUp != 0 {
						dRot0 -= step
					}
				}
			}
		}
		k.lastTick = now
	}

	v := w.frame.View
	changed := false
	if (dPan0 != 0 || dPan1 != 0) && !w.fixMove {
		scale := w.canvasScale()
		v.Center[0] += dPan0 * scale
		v.Center[1] += dPan1 * scale
		changed = true
	}
	if (dRot0 != 0 || dRot1 != 0) && !w.fixRotate {
		v.Angle[0] += dRot0
		v.Angle[1] += dRot1
		changed = true
	}
	if changed {
		w.cancelViewAnimation()
		w.sceneDirty.Store(true)
	}
}
