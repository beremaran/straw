package curl

/*
#cgo CFLAGS: -I${SRCDIR}/../deps/include
#cgo LDFLAGS: ${SRCDIR}/../deps/libcurl-impersonate.a -lstdc++ -lm -lz -ldl -lpthread
#include <stdlib.h>
#include "curl/curl.h"

// C shims for variadic curl_easy_setopt
static inline int _curl_easy_setopt_string(void* curl, int option, const char* param) {
    return curl_easy_setopt(curl, option, param);
}

static inline int _curl_easy_setopt_long(void* curl, int option, long param) {
    return curl_easy_setopt(curl, option, param);
}

static inline int _curl_easy_setopt_pointer(void* curl, int option, void* param) {
    return curl_easy_setopt(curl, option, param);
}

static inline int _curl_easy_getinfo_long(void* curl, int info, long* ret) {
    return curl_easy_getinfo(curl, info, ret);
}

static inline int _curl_easy_getinfo_string(void* curl, int info, char** ret) {
    return curl_easy_getinfo(curl, info, ret);
}

static inline int _curl_easy_getinfo_double(void* curl, int info, double* ret) {
    return curl_easy_getinfo(curl, info, ret);
}

// Forward declarations of Go callbacks
extern size_t goWriteCallback(char *ptr, size_t size, size_t nmemb, void *userdata);
extern size_t goHeaderCallback(char *ptr, size_t size, size_t nmemb, void *userdata);

static inline int setup_callbacks(void* curl, void* userdata) {
    int r;
    r = curl_easy_setopt(curl, CURLOPT_WRITEFUNCTION, goWriteCallback);
    if (r != 0) return r;
    r = curl_easy_setopt(curl, CURLOPT_WRITEDATA, userdata);
    if (r != 0) return r;
    r = curl_easy_setopt(curl, CURLOPT_HEADERFUNCTION, goHeaderCallback);
    if (r != 0) return r;
    r = curl_easy_setopt(curl, CURLOPT_HEADERDATA, userdata);
    return r;
}
*/
import "C"
import (
	"bytes"
	"fmt"
	"runtime/cgo"
	"sync"
	"unsafe"
)

var globalInit sync.Once

// Init initializes the global libcurl state.
func Init() {
	globalInit.Do(func() {
		C.curl_global_init(C.CURL_GLOBAL_ALL)
	})
}

// Easy represents a libcurl easy handle wrapper.
type Easy struct {
	handle    unsafe.Pointer
	cgoHandle cgo.Handle
	hasHandle bool

	writeFunc  func([]byte) int
	headerFunc func([]byte) int

	Buf       bytes.Buffer
	HeaderBuf bytes.Buffer

	// Keep track of dynamically allocated strings to free them on perform/cleanup
	allocated []unsafe.Pointer
}

// NewEasy creates and initializes a new Easy handle.
func NewEasy() *Easy {
	Init()
	ptr := C.curl_easy_init()
	if ptr == nil {
		return nil
	}

	e := &Easy{
		handle: ptr,
	}
	e.cgoHandle = cgo.NewHandle(e)
	e.hasHandle = true

	C.setup_callbacks(e.handle, unsafe.Pointer(e.cgoHandle))
	return e
}

// Cleanup releases the easy handle.
func (e *Easy) Cleanup() {
	if e.handle != nil {
		C.curl_easy_cleanup(e.handle)
		e.handle = nil
	}
	if e.hasHandle {
		e.cgoHandle.Delete()
		e.hasHandle = false
	}
	e.freeAllocated()
}

func (e *Easy) freeAllocated() {
	for _, ptr := range e.allocated {
		C.free(ptr)
	}
	e.allocated = nil
}

// Reset resets the easy handle state.
func (e *Easy) Reset() {
	if e.handle != nil {
		C.curl_easy_reset(e.handle)
		e.Buf.Reset()
		e.HeaderBuf.Reset()
		e.freeAllocated()
		// Re-setup callbacks after reset
		C.setup_callbacks(e.handle, unsafe.Pointer(e.cgoHandle))
	}
}

// Impersonate configures TLS/JA3/HTTP2 fingerprints.
func (e *Easy) Impersonate(target string, defaultHeaders bool) error {
	cTarget := C.CString(target)
	defer C.free(unsafe.Pointer(cTarget))

	var defHeaders C.int
	if defaultHeaders {
		defHeaders = 1
	}

	ret := C.curl_easy_impersonate(e.handle, cTarget, defHeaders)
	if ret != 0 {
		return fmt.Errorf("curl_easy_impersonate failed with code: %d", ret)
	}
	return nil
}

// SetoptLong sets an integer option.
func (e *Easy) SetoptLong(opt int, val int) error {
	ret := C._curl_easy_setopt_long(e.handle, C.int(opt), C.long(val))
	if ret != 0 {
		return fmt.Errorf("setopt failed: %d", ret)
	}
	return nil
}

// SetoptString sets a string option.
func (e *Easy) SetoptString(opt int, val string) error {
	cStr := C.CString(val)
	// We must keep this string allocated until perform is done.
	e.allocated = append(e.allocated, unsafe.Pointer(cStr))

	ret := C._curl_easy_setopt_string(e.handle, C.int(opt), cStr)
	if ret != 0 {
		return fmt.Errorf("setopt failed: %d", ret)
	}
	return nil
}

// SetoptPointer sets a pointer option.
func (e *Easy) SetoptPointer(opt int, val unsafe.Pointer) error {
	ret := C._curl_easy_setopt_pointer(e.handle, C.int(opt), val)
	if ret != 0 {
		return fmt.Errorf("setopt failed: %d", ret)
	}
	return nil
}

// GetinfoLong retrieves an integer info.
func (e *Easy) GetinfoLong(info int) (int, error) {
	var val C.long
	ret := C._curl_easy_getinfo_long(e.handle, C.int(info), &val)
	if ret != 0 {
		return 0, fmt.Errorf("getinfo failed: %d", ret)
	}
	return int(val), nil
}

// GetinfoString retrieves a string info.
func (e *Easy) GetinfoString(info int) (string, error) {
	var val *C.char
	ret := C._curl_easy_getinfo_string(e.handle, C.int(info), &val)
	if ret != 0 {
		return "", fmt.Errorf("getinfo failed: %d", ret)
	}
	if val == nil {
		return "", nil
	}
	return C.GoString(val), nil
}

// GetinfoDouble retrieves a double (float64) info.
func (e *Easy) GetinfoDouble(info int) (float64, error) {
	var val C.double
	ret := C._curl_easy_getinfo_double(e.handle, C.int(info), &val)
	if ret != 0 {
		return 0, fmt.Errorf("getinfo failed: %d", ret)
	}
	return float64(val), nil
}

// SetWriteCallback sets a custom write callback function.
func (e *Easy) SetWriteCallback(cb func([]byte) int) {
	e.writeFunc = cb
}

// SetHeaderCallback sets a custom header callback function.
func (e *Easy) SetHeaderCallback(cb func([]byte) int) {
	e.headerFunc = cb
}

// Perform executes the request.
func (e *Easy) Perform() error {
	// Clear buffers before performing
	e.Buf.Reset()
	e.HeaderBuf.Reset()

	ret := C.curl_easy_perform(e.handle)
	// After performing, we can safely free any allocated options strings
	e.freeAllocated()

	if ret != 0 {
		return fmt.Errorf("perform failed with code: %d", ret)
	}
	return nil
}

//export goWriteCallback
func goWriteCallback(ptr *C.char, size C.size_t, nmemb C.size_t, userdata unsafe.Pointer) C.size_t {
	length := size * nmemb
	data := C.GoBytes(unsafe.Pointer(ptr), C.int(length))

	h := cgo.Handle(userdata)
	e := h.Value().(*Easy)
	if e.writeFunc != nil {
		return C.size_t(e.writeFunc(data))
	}
	e.Buf.Write(data)
	return length
}

//export goHeaderCallback
func goHeaderCallback(ptr *C.char, size C.size_t, nmemb C.size_t, userdata unsafe.Pointer) C.size_t {
	length := size * nmemb
	data := C.GoBytes(unsafe.Pointer(ptr), C.int(length))

	h := cgo.Handle(userdata)
	e := h.Value().(*Easy)
	if e.headerFunc != nil {
		return C.size_t(e.headerFunc(data))
	}
	e.HeaderBuf.Write(data)
	return length
}

// Slist represents a linked list of strings used by libcurl.
type Slist struct {
	ptr *C.struct_curl_slist
}

// NewSlist creates a new Slist.
func NewSlist() *Slist {
	return &Slist{}
}

// Append appends a string to the list.
func (s *Slist) Append(str string) {
	cStr := C.CString(str)
	defer C.free(unsafe.Pointer(cStr))
	s.ptr = C.curl_slist_append(s.ptr, cStr)
}

// Free releases the list.
func (s *Slist) Free() {
	if s.ptr != nil {
		C.curl_slist_free_all(s.ptr)
		s.ptr = nil
	}
}

// Ptr returns the underlying C pointer.
func (s *Slist) Ptr() unsafe.Pointer {
	return unsafe.Pointer(s.ptr)
}
