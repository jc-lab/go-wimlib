package binding

/*
#include <wimlib.h>
*/
import "C"

import (
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

func malloc(size int) unsafe.Pointer {
	return C.malloc(C.ulonglong(size))
}

// convertToTchar converts a Go string to a UTF-16 wimlib_tchar string.
// The buffer is pinned until the returned free func is called: this keeps it
// alive and lets callers store the pointer in Go memory that is passed to C
// (e.g. the path arrays of ExtractPaths), which cgo forbids for unpinned
// Go pointers.
func convertToTchar(s string) (*C.wimlib_tchar, func()) {
	buf := windows.StringToUTF16(s)
	var pinner runtime.Pinner
	pinner.Pin(&buf[0])
	return (*C.wimlib_tchar)(unsafe.Pointer(&buf[0])), pinner.Unpin
}

func convertFromTchar(tstr *C.wimlib_tchar) string {
	return windows.UTF16PtrToString((*uint16)(tstr))
}
