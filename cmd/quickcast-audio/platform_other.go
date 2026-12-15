//go:build !windows

package main

import (
	"context"
	"errors"
	"log"
)

var errUnsupported = errors.New("o QuickCast Audio funciona apenas no Windows 11")

func checkSupported() error { return errUnsupported }

func askOrigin(string) bool { return false }

func alert(_, text string) { log.Print(text) }

func capture(context.Context, []string, func([]byte), func(string)) error { return errUnsupported }
