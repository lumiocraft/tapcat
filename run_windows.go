//go:build windows

package main

import "github.com/lumiocraft/lumio-tapcat/internal/overlay"

func run(scale float64) error { return overlay.Run(version, scale) }
