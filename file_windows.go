package file

import (
	"fmt"
	"syscall"
	"unsafe"
)

var getLogicalDriveStrings *syscall.LazyProc

func init() {
	libkernel32 := syscall.NewLazyDLL("kernel32.dll")
	getLogicalDriveStrings = libkernel32.NewProc("GetLogicalDriveStringsW")
}

func GetDrivers() ([]string, error) {
	buf := make([]uint16, 128)
	ret, _, _ := syscall.SyscallN(getLogicalDriveStrings.Addr(), uintptr(len(buf)*2), uintptr(unsafe.Pointer(&buf[0])))
	n := int(ret)
	if n == 0 {
		return nil, fmt.Errorf("get drivers failed with error: %d", syscall.GetLastError())
	}
	drivers := make([]string, 0, n/4)
	for i := 0; i < n; i += 4 {
		drivers = append(drivers, syscall.UTF16ToString(buf[i:]))
	}
	return drivers, nil
}

func IsHidden(path string) bool {
	attr, err := getFileAttributes(path)
	if err != nil {
		return true
	}
	return attr&syscall.FILE_ATTRIBUTE_HIDDEN > 0
}

func IsSystem(path string) bool {
	attr, err := getFileAttributes(path)
	if err != nil {
		return true
	}
	return attr&syscall.FILE_ATTRIBUTE_SYSTEM > 0
}

func IsHiddenOrSystem(path string) bool {
	attr, err := getFileAttributes(path)
	if err != nil {
		return true
	}
	return attr&(syscall.FILE_ATTRIBUTE_HIDDEN|syscall.FILE_ATTRIBUTE_SYSTEM) > 0
}

func getFileAttributes(path string) (uint32, error) {
	ptr, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return 0, err
	}
	return syscall.GetFileAttributes(ptr)
}
