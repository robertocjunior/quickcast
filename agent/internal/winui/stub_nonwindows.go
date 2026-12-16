//go:build !windows

package winui

import "errors"

func AcquireSingleInstance() (uintptr, bool, error) { return 1, true, nil }
func ReleaseSingleInstance(_ uintptr)               {}
func SetAutostart(_ bool) error                     { return nil }
func IsAutostartEnabled() bool                      { return false }
func CopyToClipboard(_ string) error                { return errors.New("clipboard only supported on Windows") }
func OpenURL(_ string)                              {}

type Tray struct {
	ctrl Controller
}

func NewTray(ctrl Controller, _ string) *Tray { return &Tray{ctrl: ctrl} }
func (t *Tray) Run() error                    { return errors.New("system tray only supported on Windows") }
func (t *Tray) Refresh()                      {}
func (t *Tray) Notify(_, _ string, _ bool)    {}
func (t *Tray) Close()                        {}
