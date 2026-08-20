//go:build windows

package main

import (
	"reflect"
	"testing"

	"golang.org/x/sys/windows"
)

func TestAwakeControllerUsesOneOSThread(t *testing.T) {
	var states []bool
	var threadIDs []uint32
	controller := newAwakeController(func(on bool) error {
		states = append(states, on)
		threadIDs = append(threadIDs, windows.GetCurrentThreadId())
		return nil
	})

	for _, on := range []bool{true, false, true} {
		if err := controller.Set(on); err != nil {
			t.Fatalf("Set(%v) returned error: %v", on, err)
		}
	}
	if err := controller.Close(); err != nil {
		t.Fatalf("Close() returned error: %v", err)
	}

	wantStates := []bool{true, false, true, false}
	if !reflect.DeepEqual(states, wantStates) {
		t.Fatalf("states = %v, want %v", states, wantStates)
	}
	for _, threadID := range threadIDs[1:] {
		if threadID != threadIDs[0] {
			t.Fatalf("execution state calls used different OS threads: %v", threadIDs)
		}
	}
}
