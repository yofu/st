//go:build windows

package stgio

var asyncKeyStateProc = pointerUser32.NewProc("GetAsyncKeyState")

const (
	vkShift   = 0x10
	vkControl = 0x11
)

func winKeyDown(vk uintptr) bool {
	if asyncKeyStateProc.Find() != nil {
		return false
	}
	r, _, _ := asyncKeyStateProc.Call(vk)
	return (r & 0x8000) != 0
}

func platformKeyNavState() (ctrlDown, shiftDown bool, dirs keyNavDir, supported bool) {
	if asyncKeyStateProc.Find() != nil {
		return false, false, 0, false
	}
	ctrlDown = winKeyDown(vkControl)
	shiftDown = winKeyDown(vkShift)
	if winKeyDown('H') {
		dirs |= keyNavLeft
	}
	if winKeyDown('J') {
		dirs |= keyNavDown
	}
	if winKeyDown('K') {
		dirs |= keyNavUp
	}
	if winKeyDown('L') {
		dirs |= keyNavRight
	}
	return ctrlDown, shiftDown, dirs, true
}
