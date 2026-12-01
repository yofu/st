//go:build !windows

package stgio

func platformKeyNavState() (ctrlDown, shiftDown bool, dirs keyNavDir, supported bool) {
	return false, false, 0, false
}
