//go:build windows && (amd64 || arm64)

// serves: F60

package main

import (
	"errors"
	"fmt"
	"math"
	"unsafe"
)

// This file is the sound of the call microphone on Windows (F60.a): a stream of the Core Audio API for each device, in
// shared mode, so that other programs keep their devices (audioclient.h, endpointvolume.h). Windows changes the rate and the
// form of a device that has others than ours.

var (
	audioClient    = guid{0x1CB9AD4C, 0xDBFA, 0x4C32, [8]byte{0xB1, 0x78, 0xC2, 0xF5, 0x68, 0xA7, 0x03, 0xB2}}
	captureClient  = guid{0xC8ADBD64, 0xE71E, 0x48A0, [8]byte{0xA4, 0xDE, 0x18, 0x5C, 0x39, 0x5C, 0xD3, 0x17}}
	renderClient   = guid{0xF294ACFC, 0x3146, 0x4483, [8]byte{0xA7, 0xBF, 0xAD, 0xDC, 0xA7, 0xC2, 0x60, 0xE2}}
	endpointVolume = guid{0x5CDF2C82, 0x841E, 0x4546, [8]byte{0x97, 0x22, 0x0C, 0xF7, 0x40, 0x78, 0x22, 0x9A}}
)

// The places of the methods.
const (
	enumDefault    = 4 // IMMDeviceEnumerator
	enumDevice     = 5
	deviceActivate = 3 // IMMDevice

	clientInitialize = 3 // IAudioClient
	clientSize       = 4
	clientPadding    = 6
	clientStart      = 10
	clientStop       = 11
	clientService    = 14

	captureTake    = 3 // IAudioCaptureClient
	captureRelease = 4
	captureNext    = 5

	renderTake    = 3 // IAudioRenderClient
	renderRelease = 4

	volumeLevel = 9 // IAudioEndpointVolume: GetMasterVolumeLevelScalar
	volumeMute  = 15
)

const (
	forCalls = 2 // eCommunications

	flagLoopback = 0x00020000 // record what a playback device plays
	flagConvert  = 0x80000000 // AUDCLNT_STREAMFLAGS_AUTOCONVERTPCM
	flagQuality  = 0x08000000 // AUDCLNT_STREAMFLAGS_SRC_DEFAULT_QUALITY
	flagSilent   = 2          // AUDCLNT_BUFFERFLAGS_SILENT

	bufferTime = 200 * 10000 // 200 ms in units of 100 ns
	frameBytes = channels * 2
)

// format is WAVEFORMATEX: 48,000 frames a second of two samples with 16 bits.
type format struct {
	tag, channels        uint16
	rate, bytesPerSecond uint32
	bytesPerFrame, bits  uint16
	more                 uint16
}

// reason gives an error of a stream with what a person can act on.
func reason(err error) error {
	var r result
	if !errors.As(err, &r) {
		return err
	}
	switch uint32(r) {
	case 0x80070005: // E_ACCESSDENIED
		return errBlocked
	case 0x8889000A: // AUDCLNT_E_DEVICE_IN_USE
		return errHeld
	case 0x88890004, 0x88890026, 0x80070490: // the device is gone, its resources are, or it is not found
		return errGone
	}
	return err
}

func (c *core) usual() (mic, call string) {
	id := func(flow uintptr) string {
		var o *object
		if c.enum.call(enumDefault, flow, forCalls, uintptr(unsafe.Pointer(&o))) != nil {
			return ""
		}
		defer o.release()
		var p *uint16
		if o.call(deviceID, uintptr(unsafe.Pointer(&p))) != nil {
			return ""
		}
		return text(p)
	}
	return id(records), id(playback)
}

// activate gives the interface g of the device d.
func (c *core) activate(d device, g *guid) (*object, error) {
	id, err := wide(d.id)
	if err != nil {
		return nil, err
	}
	var o, out *object
	if err := c.enum.call(enumDevice, uintptr(unsafe.Pointer(id)), uintptr(unsafe.Pointer(&o))); err != nil {
		return nil, reason(err)
	}
	defer o.release()
	if err := o.call(deviceActivate, g.ptr(), inProcess, 0, uintptr(unsafe.Pointer(&out))); err != nil {
		return nil, reason(err)
	}
	return out, nil
}

func (c *core) silent(d device) bool {
	o, err := c.activate(d, &endpointVolume)
	if err != nil {
		return false
	}
	defer o.release()
	var level float32
	var mute int32
	known := o.call(volumeLevel, uintptr(unsafe.Pointer(&level))) == nil && o.call(volumeMute, uintptr(unsafe.Pointer(&mute))) == nil
	return known && (mute != 0 || math.Abs(float64(level)) < 0.001)
}

// stream is a device that records or plays: the client of Windows, and the part of it that takes or gives the sound.
type stream struct {
	client, service *object
	size            uint32 // the frames that its buffer holds
}

// stream opens the device d with the flags, and the service g of it.
func (c *core) stream(d device, flags uintptr, g *guid) (*stream, error) {
	client, err := c.activate(d, &audioClient)
	if err != nil {
		return nil, err
	}
	s := &stream{client: client}
	f := format{tag: 1, channels: channels, rate: rate, bytesPerSecond: rate * frameBytes, bytesPerFrame: frameBytes, bits: 16}
	err = client.call(clientInitialize, 0, flags|flagConvert|flagQuality, bufferTime, 0, uintptr(unsafe.Pointer(&f)), 0)
	if err == nil {
		err = client.call(clientSize, uintptr(unsafe.Pointer(&s.size)))
	}
	if err == nil {
		err = client.call(clientService, g.ptr(), uintptr(unsafe.Pointer(&s.service)))
	}
	if err != nil {
		s.close()
		return nil, reason(err)
	}
	return s, nil
}

func (s *stream) close() {
	_ = s.client.call(clientStop)
	s.service.release()
	s.client.release()
}

type recorder struct{ *stream }

func (c *core) record(d device) (source, error) {
	flags := uintptr(0)
	if !d.records {
		flags = flagLoopback
	}
	s, err := c.stream(d, flags, &captureClient)
	if err != nil {
		return nil, err
	}
	if err := s.client.call(clientStart); err != nil {
		s.close()
		return nil, reason(err)
	}
	return recorder{s}, nil
}

func (r recorder) read() ([]int16, error) {
	var out []int16
	for {
		var next uint32
		if err := r.service.call(captureNext, uintptr(unsafe.Pointer(&next))); err != nil {
			return nil, reason(err)
		}
		if next == 0 {
			return out, nil
		}
		var data *int16
		var frames, flags uint32
		if err := r.service.call(captureTake, uintptr(unsafe.Pointer(&data)), uintptr(unsafe.Pointer(&frames)), uintptr(unsafe.Pointer(&flags)), 0, 0); err != nil {
			return nil, reason(err)
		}
		n := int(frames) * channels
		switch {
		case n == 0:
		case flags&flagSilent != 0 || data == nil:
			out = append(out, make([]int16, n)...)
		default:
			out = append(out, unsafe.Slice(data, n)...)
		}
		if err := r.service.call(captureRelease, uintptr(frames)); err != nil {
			return nil, reason(err)
		}
	}
}

type player struct{ *stream }

func (c *core) play(d device) (sink, error) {
	if d.records {
		return nil, fmt.Errorf("%s is no playback device", d.name)
	}
	s, err := c.stream(d, 0, &renderClient)
	if err != nil {
		return nil, err
	}
	p := player{s}
	if err := p.write(make([]int16, ahead*channels)); err != nil { // silence first, so that the first turn is not late
		s.close()
		return nil, err
	}
	if err := s.client.call(clientStart); err != nil {
		s.close()
		return nil, reason(err)
	}
	return p, nil
}

func (p player) room() (int, error) {
	var waits uint32
	if err := p.client.call(clientPadding, uintptr(unsafe.Pointer(&waits))); err != nil {
		return 0, reason(err)
	}
	return max(min(ahead, int(p.size))-int(waits), 0), nil
}

func (p player) write(s []int16) error {
	n := len(s) / channels
	var data *int16
	if err := p.service.call(renderTake, uintptr(n), uintptr(unsafe.Pointer(&data))); err != nil {
		return reason(err)
	}
	if n > 0 && data != nil {
		copy(unsafe.Slice(data, len(s)), s)
	}
	if err := p.service.call(renderRelease, uintptr(n), 0); err != nil {
		return reason(err)
	}
	return nil
}
