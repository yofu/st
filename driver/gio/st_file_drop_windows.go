//go:build windows

package stgio

import (
	"image"
	"sync"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	wmDropFiles        = 0x0233
	wmCopyGlobalData   = 0x0049
	msgfltAllow        = 1
	fileDropSubclassID = 0x53544452 // "STDR"
)

type win32Point struct {
	X int32
	Y int32
}

var (
	shell32DLL                 = windows.NewLazySystemDLL("shell32.dll")
	dragAcceptFilesProc        = shell32DLL.NewProc("DragAcceptFiles")
	dragQueryPointProc         = shell32DLL.NewProc("DragQueryPoint")
	dragQueryFileWProc         = shell32DLL.NewProc("DragQueryFileW")
	dragFinishProc             = shell32DLL.NewProc("DragFinish")
	changeWindowMsgFilterEx    = pointerUser32.NewProc("ChangeWindowMessageFilterEx")

	fileDropSubclassCallback uintptr

	dropWindowsMu sync.RWMutex
	dropWindows   = map[uintptr]*Window{}
)

func init() {
	fileDropSubclassCallback = syscall.NewCallback(fileDropSubclassProc)
}

func registerDropWindow(hwnd uintptr, w *Window) {
	dropWindowsMu.Lock()
	dropWindows[hwnd] = w
	dropWindowsMu.Unlock()
}

func unregisterDropWindow(hwnd uintptr) {
	dropWindowsMu.Lock()
	delete(dropWindows, hwnd)
	dropWindowsMu.Unlock()
}

func lookupDropWindow(hwnd uintptr) *Window {
	dropWindowsMu.RLock()
	w := dropWindows[hwnd]
	dropWindowsMu.RUnlock()
	return w
}

func queryDroppedFiles(hDrop uintptr) (image.Point, []string) {
	if hDrop == 0 {
		return image.Point{}, nil
	}
	defer dragFinishProc.Call(hDrop)

	var pt win32Point
	dragQueryPointProc.Call(hDrop, uintptr(unsafe.Pointer(&pt)))

	count, _, _ := dragQueryFileWProc.Call(hDrop, 0xFFFFFFFF, 0, 0)
	if count == 0 {
		return image.Pt(int(pt.X), int(pt.Y)), nil
	}
	paths := make([]string, 0, count)
	for i := uintptr(0); i < count; i++ {
		n, _, _ := dragQueryFileWProc.Call(hDrop, i, 0, 0)
		if n == 0 {
			continue
		}
		buf := make([]uint16, n+1)
		got, _, _ := dragQueryFileWProc.Call(hDrop, i, uintptr(unsafe.Pointer(&buf[0])), n+1)
		if got > 0 {
			paths = append(paths, windows.UTF16ToString(buf[:got]))
		}
	}
	return image.Pt(int(pt.X), int(pt.Y)), paths
}

func fileDropSubclassProc(hwnd, msg, wParam, lParam, uIdSubclass, dwRefData uintptr) uintptr {
	switch msg {
	case wmDropFiles:
		pt, paths := queryDroppedFiles(wParam)
		if w := lookupDropWindow(hwnd); w != nil && len(paths) > 0 {
			w.handleDroppedFiles(pt, paths)
		}
		return 0
	case wmNCDestroy:
		unregisterDropWindow(hwnd)
		if dragAcceptFilesProc.Find() == nil {
			dragAcceptFilesProc.Call(hwnd, 0)
		}
		removeWindowSubclassProc.Call(hwnd, fileDropSubclassCallback, uIdSubclass)
	}
	ret, _, _ := defSubclassProc.Call(hwnd, msg, wParam, lParam)
	return ret
}

// installFileDropSubclass enables Win32 Explorer file drag-and-drop on hwnd.
// Must be called on the OS thread that owns hwnd (via app.Window.Run).
func installFileDropSubclass(hwnd uintptr, w *Window) bool {
	if hwnd == 0 || w == nil {
		return false
	}
	for _, p := range []*windows.LazyProc{
		setWindowSubclassProc, removeWindowSubclassProc, defSubclassProc,
		dragAcceptFilesProc, dragQueryPointProc, dragQueryFileWProc, dragFinishProc,
	} {
		if p.Find() != nil {
			return false
		}
	}
	registerDropWindow(hwnd, w)
	dragAcceptFilesProc.Call(hwnd, 1)
	if changeWindowMsgFilterEx.Find() == nil {
		changeWindowMsgFilterEx.Call(hwnd, wmDropFiles, msgfltAllow, 0)
		changeWindowMsgFilterEx.Call(hwnd, wmCopyGlobalData, msgfltAllow, 0)
	}
	ok, _, _ := setWindowSubclassProc.Call(hwnd, fileDropSubclassCallback, fileDropSubclassID, 0)
	if ok == 0 {
		unregisterDropWindow(hwnd)
		dragAcceptFilesProc.Call(hwnd, 0)
		return false
	}
	return true
}
