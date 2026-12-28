//go:build windows && (amd64 || arm64)

// serves: F60

package main

import (
	"errors"
	"runtime"
	"unsafe"
)

// The names of the Core Audio API (mmdeviceapi.h, functiondiscoverykeys_devpkey.h).
var (
	classEnumerator = guid{0xBCDE0395, 0xE52F, 0x467C, [8]byte{0x8E, 0x3D, 0xC4, 0x57, 0x92, 0x91, 0x69, 0x2E}}
	enumerator      = guid{0xA95664D2, 0x9614, 0x4F35, [8]byte{0xA7, 0x46, 0xDE, 0x8D, 0xB6, 0x36, 0x17, 0xE6}}
	keyName         = key{guid{0xA45C254E, 0xDF1C, 0x4EFD, [8]byte{0x80, 0x20, 0x67, 0xD1, 0x46, 0xA8, 0x50, 0xE0}}, 14}
	keyCard         = key{guid{0x026E516E, 0xB814, 0x414B, [8]byte{0x83, 0xCD, 0x85, 0x6D, 0x6F, 0xEF, 0x48, 0x22}}, 2}
)

// key names a property of a device.
type key struct {
	set guid
	id  uint32
}

// variant is a value of a property.
type variant struct {
	kind uint16
	_    [3]uint16
	text *uint16
	_    uintptr
}

const (
	kindText = 31 // VT_LPWSTR
	allFlows = 2  // eAll
	playback = 0  // eRender
	records  = 1  // eCapture

	stateActive    = 1
	stateDisabled  = 2
	stateUnplugged = 8
	inProcess      = 23 // CLSCTX_ALL
)

// The places of the methods.
const (
	enumEndpoints   = 3 // IMMDeviceEnumerator
	collectionCount = 3 // IMMDeviceCollection
	collectionItem  = 4
	deviceStore     = 4 // IMMDevice
	deviceID        = 5
	deviceState     = 6
	storeValue      = 5 // IPropertyStore
)

// core is the Core Audio API of Windows. It reads; nothing here sets a device, a default or a level.
type core struct {
	enum *object
}

// open starts the use of COM on this thread, which the tool keeps.
func open() (sound, error) {
	runtime.LockOSThread()
	if r, _, _ := coInitializeEx.Call(0, 0); int32(r) < 0 {
		return nil, result(r)
	}
	c := &core{}
	r, _, _ := coCreateInstance.Call(classEnumerator.ptr(), 0, inProcess, enumerator.ptr(), uintptr(unsafe.Pointer(&c.enum)))
	if int32(r) < 0 {
		coUninitialize.Call()
		return nil, result(r)
	}
	return c, nil
}

func (c *core) close() {
	c.enum.release()
	coUninitialize.Call()
	runtime.UnlockOSThread()
}

func (c *core) devices() ([]device, error) {
	var out []device
	for _, flow := range []uintptr{records, playback} {
		var all *object
		if err := c.enum.call(enumEndpoints, flow, stateActive|stateDisabled|stateUnplugged, uintptr(unsafe.Pointer(&all))); err != nil {
			return nil, err
		}
		var n uint32
		err := all.call(collectionCount, uintptr(unsafe.Pointer(&n)))
		for i := uint32(0); err == nil && i < n; i++ {
			var o *object
			if err = all.call(collectionItem, uintptr(i), uintptr(unsafe.Pointer(&o))); err != nil {
				break
			}
			d, e := describe(o)
			o.release()
			if e == nil { // a device that went meanwhile is none
				d.records = flow == records
				out = append(out, d)
			}
		}
		all.release()
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}

// describe reads what Windows says of the device o.
func describe(o *object) (d device, err error) {
	var id *uint16
	if err := o.call(deviceID, uintptr(unsafe.Pointer(&id))); err != nil {
		return d, err
	}
	d.id = text(id)
	var state uint32
	if err := o.call(deviceState, uintptr(unsafe.Pointer(&state))); err != nil {
		return d, err
	}
	switch state {
	case stateActive:
		d.state = isOn
	case stateUnplugged:
		d.state = unplugged
	default:
		d.state = switchedOff
	}
	var store *object
	if err := o.call(deviceStore, 0, uintptr(unsafe.Pointer(&store))); err != nil {
		return d, err
	}
	defer store.release()
	if d.name = property(store, &keyName); d.name == "" {
		return d, errors.New("a device with no name")
	}
	d.card = property(store, &keyCard)
	return d, nil
}

// property gives a text property, "" for none.
func property(store *object, k *key) string {
	var v variant
	if store.call(storeValue, uintptr(unsafe.Pointer(k)), uintptr(unsafe.Pointer(&v))) != nil {
		return ""
	}
	defer propVariantClear.Call(uintptr(unsafe.Pointer(&v)))
	if v.kind != kindText || v.text == nil {
		return ""
	}
	return utf16(v.text)
}
