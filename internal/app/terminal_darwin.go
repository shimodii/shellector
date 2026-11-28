package app

import "syscall"

const (
	terminalGetAttrs = syscall.TIOCGETA
	terminalSetAttrs = syscall.TIOCSETA
)

func inputReady(fd uintptr, timeoutMillis int) bool {
	var set syscall.FdSet
	index := fd / 32
	if index >= uintptr(len(set.Bits)) {
		return false
	}
	mask := int32(1) << (fd % 32)
	set.Bits[index] = mask
	timeout := syscall.NsecToTimeval(int64(timeoutMillis) * 1e6)
	return syscall.Select(int(fd)+1, &set, nil, nil, &timeout) == nil && set.Bits[index]&mask != 0
}
