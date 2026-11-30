//go:build windows

package main

import "github.com/botyoiu852/lumio-tapcat/internal/overlay"

func run(scale float64) error { return overlay.Run(version, scale) }
