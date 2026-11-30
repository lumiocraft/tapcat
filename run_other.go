//go:build !windows

package main

import (
	"errors"
)

func run(scale float64) error {
	return errors.New("the desktop overlay is Windows-only for now (macOS and Linux are planned). " +
		"You can still preview the cat with: lumio-tapcat --export-gif cat.gif")
}
