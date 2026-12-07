// Package switchprogress reports the single interactive Relais switch.
package switchprogress

import (
	"errors"
	"sync"
)

var state struct {
	sync.Mutex
	phase string
}

func Begin()        { state.Lock(); defer state.Unlock(); state.phase = "prepare" }
func End()          { state.Lock(); defer state.Unlock(); state.phase = "" }
func Phase() string { state.Lock(); defer state.Unlock(); return state.phase }
func Cancel() bool {
	state.Lock()
	defer state.Unlock()
	switch state.phase {
	case "prepare", "close", "cancel":
		state.phase = "cancel"
		return true
	}
	return false
}

// Advance and Cancel share the commit boundary. Once writes start they finish uninterrupted.
func Advance(next string) error {
	state.Lock()
	defer state.Unlock()
	if state.phase == "cancel" {
		return errors.New("Bascule annulée.")
	}
	if state.phase != "" {
		state.phase = next
	}
	return nil
}
func Check() error {
	if Phase() == "cancel" {
		return errors.New("Bascule annulée.")
	}
	return nil
}
