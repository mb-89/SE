//go:build windows && (amd64 || arm64)

// serves: F60

package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
	"unsafe"
)

// These tests need a Windows computer with sound and a way that is ready (se tool call-listener check). A person runs them:
// the README of the tool has the commands. The variable SE_AUDIO is 1.

func withSound(t *testing.T) *core {
	t.Helper()
	if os.Getenv("SE_AUDIO") != "1" {
		t.Skip("a Windows computer with sound: set SE_AUDIO=1")
	}
	s, err := open()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.close)
	return s.(*core)
}

// asTool makes the test binary the tool itself, so that a test can start and kill it.
const asTool = "CALL_LISTENER_TEST_TOOL"

func TestMain(m *testing.M) {
	if word := os.Getenv(asTool); word != "" {
		os.Args = []string{os.Args[0], word}
		main()
	}
	os.Exit(m.Run())
}

func started(t *testing.T) *exec.Cmd {
	t.Helper()
	c := exec.Command(os.Args[0])
	c.Env = append(os.Environ(), asTool+"=start")
	c.Stdout, c.Stderr = os.Stdout, os.Stderr
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Process.Kill() })
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
		if _, runs := (place{}).look(); runs {
			return c
		}
	}
	t.Fatal("the tool does not run after 5 s: see its line above")
	return nil
}

// settings gives every default device, level and mute of the computer.
func settings(t *testing.T, c *core) string {
	t.Helper()
	var out strings.Builder
	for _, flow := range []uintptr{records, playback} {
		for role := range uintptr(3) {
			var o *object
			if c.enum.call(enumDefault, flow, role, uintptr(unsafe.Pointer(&o))) != nil {
				continue
			}
			d, _ := describe(o)
			o.release()
			fmt.Fprintf(&out, "default %d %d: %s\n", flow, role, d.id)
		}
	}
	ds, err := c.devices()
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range ds {
		if o, err := c.activate(d, &endpointVolume); err == nil {
			var level float32
			var mute int32
			_ = o.call(volumeLevel, uintptr(unsafe.Pointer(&level)))
			_ = o.call(volumeMute, uintptr(unsafe.Pointer(&mute)))
			o.release()
			fmt.Fprintf(&out, "%s: %.4f %d\n", d.name, level, mute)
		}
	}
	return out.String()
}

// T1 (F60.a, IF8.b): a tone on the call's speaker arrives in a recording of the device that the dictation app records. Speak
// while it runs: the line at the end says how loud the recording is.
func TestRealBothSides(t *testing.T) {
	c := withSound(t)
	ds, err := c.devices()
	if err != nil {
		t.Fatal(err)
	}
	mic, call := c.usual()
	p, err := plan(ds, wish{}, mic, call)
	if err != nil {
		t.Skip(err)
	}
	started(t)
	defer place{}.end(stopWait)
	_, rec, _ := route(ds)
	from, err := c.record(rec)
	if err != nil {
		t.Fatal(refusal(rec.name, err))
	}
	defer from.close()
	speaker, err := c.play(p.call)
	if err != nil {
		t.Fatal(refusal(p.call.name, err))
	}
	defer speaker.close()
	var heard []int16
	at := 0
	for end := time.Now().Add(4 * time.Second); time.Now().Before(end); time.Sleep(turn) {
		n, err := speaker.room()
		if err == nil && n > 0 {
			err = speaker.write(voice(1000, false, at, at+n))
			at += n
		}
		if err != nil {
			t.Fatal(err)
		}
		s, err := from.read()
		if err != nil {
			t.Fatal(err)
		}
		heard = append(heard, s...)
	}
	last := heard[len(heard)/4*2:]
	if tone, other := strength(last, 1000), strength(last, 1730); tone < 0.01 || tone < 10*other {
		t.Errorf("the tone of the call is not in the recording: %.4f at 1000 Hz, %.4f at 1730 Hz", tone, other)
	}
	loudest := 0
	for _, v := range last {
		loudest = max(loudest, int(v), -int(v))
	}
	t.Logf("the loudest sample of the recording is %d of 32767", loudest)
}

// T2 (F60.c): every default device, level and mute is the same before the start, after a stop, and after a killed process;
// and after the kill the tool starts again.
func TestRealAfterStopAndKill(t *testing.T) {
	c := withSound(t)
	before := settings(t, c)
	tool := started(t)
	if during := settings(t, c); during != before {
		t.Errorf("while it runs:\n%s\nbefore:\n%s", during, before)
	}
	if !(place{}).end(stopWait) {
		t.Fatal("stop does not end it")
	}
	_ = tool.Wait()
	if after := settings(t, c); after != before {
		t.Errorf("after a stop:\n%s\nbefore:\n%s", after, before)
	}
	tool = started(t)
	_ = tool.Process.Kill()
	_ = tool.Wait()
	if after := settings(t, c); after != before {
		t.Errorf("after a kill:\n%s\nbefore:\n%s", after, before)
	}
	if text, runs := (place{}).look(); runs {
		t.Errorf("after a kill it still says that it runs: %s", text)
	}
}
