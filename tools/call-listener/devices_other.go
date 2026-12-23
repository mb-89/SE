//go:build !windows || !(amd64 || arm64)

// serves: F60

package main

import "errors"

// open gives no devices: run stops before it on another system.
func open() (sound, error) {
	return nil, errors.New("this build holds no way to the audio devices of this computer")
}
