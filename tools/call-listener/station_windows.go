//go:build windows && (amd64 || arm64)

// serves: F60

package main

import (
	"syscall"
	"time"
	"unsafe"
)

// place is where the tool that runs and a second call of it meet: a named event, which asks for the end, and a named block of
// memory with one line of text. Both are of this person's session, and Windows takes them away with the process.
type place struct{}

const (
	eventName = `Local\call-listener-stop`
	textName  = `Local\call-listener-text`
	textSize  = 2048 // the bytes of the text, UTF-16 with a zero at its end

	eventChange   = 0x0002 // EVENT_MODIFY_STATE
	pageReadWrite = 0x04
	mapWrite      = 0x0002
	mapRead       = 0x0004
	alreadyThere  = syscall.Errno(183)
	forever       = 0xFFFFFFFF
)

var (
	kernel32      = syscall.NewLazyDLL("kernel32.dll")
	createEvent   = kernel32.NewProc("CreateEventW")
	openEvent     = kernel32.NewProc("OpenEventW")
	setEvent      = kernel32.NewProc("SetEvent")
	waitFor       = kernel32.NewProc("WaitForSingleObject")
	closeHandle   = kernel32.NewProc("CloseHandle")
	createMapping = kernel32.NewProc("CreateFileMappingW") // with no file: a block of memory alone
	openMapping   = kernel32.NewProc("OpenFileMappingW")
	mapView       = kernel32.NewProc("MapViewOfFile")
	unmapView     = kernel32.NewProc("UnmapViewOfFile")
)

// wide gives s as a string of Windows.
func wide(s string) (*uint16, error) { return syscall.UTF16PtrFromString(s) }

// named gives the pointer to a name of this file, which holds no zero.
func named(s string) *uint16 {
	p, _ := wide(s)
	return p
}

func (place) enter(text string) (<-chan struct{}, func(), bool, error) {
	event, _, why := createEvent.Call(0, 1, 0, uintptr(unsafe.Pointer(named(eventName))))
	if event == 0 {
		return nil, nil, false, why
	}
	if why == alreadyThere {
		closeHandle.Call(event)
		return nil, nil, false, nil
	}
	block, _, _ := createMapping.Call(uintptr(syscall.InvalidHandle), 0, pageReadWrite, 0, textSize, uintptr(unsafe.Pointer(named(textName))))
	if block != 0 { // with none, status says less
		if at, _, _ := mapView.Call(block, mapWrite, 0, 0, textSize); at != 0 {
			line, _ := syscall.UTF16FromString(text)
			line = line[:min(len(line), textSize/2-1)] // the block is all zeros, so a cut line ends too
			copy(unsafe.Slice((*uint16)(*(*unsafe.Pointer)(unsafe.Pointer(&at))), textSize/2), line)
			unmapView.Call(at)
		}
	}
	stop := make(chan struct{})
	go func() {
		waitFor.Call(event, forever)
		close(stop)
	}()
	return stop, func() {
		setEvent.Call(event) // ends the wait above
		<-stop
		closeHandle.Call(event)
		if block != 0 {
			closeHandle.Call(block)
		}
	}, true, nil
}

// runs says whether the event is there.
func (place) runs() bool {
	event, _, _ := openEvent.Call(eventChange, 0, uintptr(unsafe.Pointer(named(eventName))))
	if event == 0 {
		return false
	}
	closeHandle.Call(event)
	return true
}

func (p place) look() (string, bool) {
	if !p.runs() {
		return "", false
	}
	said := "its devices are not known"
	block, _, _ := openMapping.Call(mapRead, 0, uintptr(unsafe.Pointer(named(textName))))
	if block == 0 {
		return said, true
	}
	defer closeHandle.Call(block)
	at, _, _ := mapView.Call(block, mapRead, 0, 0, textSize)
	if at == 0 {
		return said, true
	}
	defer unmapView.Call(at)
	return utf16((*uint16)(*(*unsafe.Pointer)(unsafe.Pointer(&at)))), true
}

func (p place) end(wait time.Duration) bool {
	event, _, _ := openEvent.Call(eventChange, 0, uintptr(unsafe.Pointer(named(eventName))))
	if event == 0 {
		return true
	}
	setEvent.Call(event)
	closeHandle.Call(event)
	for until := time.Now().Add(wait); p.runs(); time.Sleep(50 * time.Millisecond) {
		if time.Now().After(until) {
			return false
		}
	}
	return true
}
