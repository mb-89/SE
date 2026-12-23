//go:build !windows || !(amd64 || arm64)

// serves: F60

package main

import (
	"errors"
	"time"
)

var errNoWay = errors.New("this build holds no way to the audio devices of this computer")

// open gives no devices: run stops before it on another system.
func open() (sound, error) { return nil, errNoWay }

// place is no place: run never asks it on another system.
type place struct{}

func (place) enter(string) (<-chan struct{}, func(), bool, error) { return nil, nil, false, errNoWay }
func (place) look() (string, bool)                                { return "", false }
func (place) end(time.Duration) bool                              { return false }
