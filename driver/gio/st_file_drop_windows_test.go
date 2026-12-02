//go:build windows

package stgio

import (
	"image"
	"runtime"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

type win32DropFilesHeader struct {
	Files uint32
	Pt    win32Point
	NC    int32
	Wide  int32
}

var (
	kernel32DLL       = windows.NewLazySystemDLL("kernel32.dll")
	globalAllocProc   = kernel32DLL.NewProc("GlobalAlloc")
	globalLockProc    = kernel32DLL.NewProc("GlobalLock")
	globalUnlockProc  = kernel32DLL.NewProc("GlobalUnlock")
	rtlMoveMemoryProc = kernel32DLL.NewProc("RtlMoveMemory")
	createWindowExW   = pointerUser32.NewProc("CreateWindowExW")
	destroyWindowProc = pointerUser32.NewProc("DestroyWindow")
	sendMessageWProc  = pointerUser32.NewProc("SendMessageW")
	hwndMessageParent = ^uintptr(2) // HWND_MESSAGE = (HWND)-3
	gmemMoveable      = uintptr(0x0002)
)

func makeTestHDrop(t *testing.T, pt image.Point, paths []string) uintptr {
	t.Helper()
	var chars []uint16
	for _, p := range paths {
		u, err := windows.UTF16FromString(p)
		if err != nil {
			t.Fatal(err)
		}
		chars = append(chars, u...)
	}
	chars = append(chars, 0) // double NUL terminator

	hdr := win32DropFilesHeader{
		Files: uint32(unsafe.Sizeof(win32DropFilesHeader{})),
		Pt:    win32Point{X: int32(pt.X), Y: int32(pt.Y)},
		NC:    0,
		Wide:  1,
	}
	hdrSize := unsafe.Sizeof(hdr)
	charsBytes := uintptr(len(chars)) * 2
	totalSize := hdrSize + charsBytes
	hMem, _, err := globalAllocProc.Call(gmemMoveable, totalSize)
	if hMem == 0 {
		t.Fatalf("GlobalAlloc failed: %v", err)
	}
	ptr, _, err := globalLockProc.Call(hMem)
	if ptr == 0 {
		t.Fatalf("GlobalLock failed: %v", err)
	}
	rtlMoveMemoryProc.Call(ptr, uintptr(unsafe.Pointer(&hdr)), hdrSize)
	rtlMoveMemoryProc.Call(ptr+hdrSize, uintptr(unsafe.Pointer(&chars[0])), charsBytes)
	globalUnlockProc.Call(hMem)
	return hMem
}

func TestWin32FileDropSubclassOpensInp(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	className, err := windows.UTF16PtrFromString("STATIC")
	if err != nil {
		t.Fatal(err)
	}
	hwnd, _, createErr := createWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		0,
		0,
		0, 0, 1200, 900,
		hwndMessageParent,
		0, 0, 0,
	)
	if hwnd == 0 {
		t.Skipf("CreateWindowExW unavailable: %v", createErr)
	}
	defer destroyWindowProc.Call(hwnd)

	h := newUIHarness(t)
	w := h.w
	if !installFileDropSubclass(hwnd, w) {
		t.Fatal("installFileDropSubclass returned false")
	}

	dir := t.TempDir()
	inpPath := writeDropTestInp(t, dir, "日本語ドロップ.inp", 4.0)
	dropPt := image.Pt(w.ui.canvasRect.Min.X+30, w.ui.canvasRect.Min.Y+30)
	hDrop := makeTestHDrop(t, dropPt, []string{inpPath})

	// WM_DROPFILES frees hDrop via DragFinish inside fileDropSubclassProc.
	sendMessageWProc.Call(hwnd, wmDropFiles, hDrop, 0)
	waitUI(t, w)
	h.frame()

	if w.frame.Path != inpPath {
		t.Fatalf("WM_DROPFILES did not open %q, got %q", inpPath, w.frame.Path)
	}
	if len(w.frame.Nodes) != 2 || len(w.frame.Elems) != 1 {
		t.Fatalf("unexpected model counts after WM_DROPFILES: nodes=%d elems=%d", len(w.frame.Nodes), len(w.frame.Elems))
	}

	// Destroying the window must unregister it cleanly from dropWindows.
	destroyWindowProc.Call(hwnd)
	if lookupDropWindow(hwnd) != nil {
		t.Fatal("WM_NCDESTROY did not unregister drop window")
	}
}
