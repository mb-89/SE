package io

type Files interface {
	Read(p string) ([]byte, error)
}
