//go:build darwin

package main

import (
	"runtime"

	"kaijuengine.com/platform/windowing"
)

// On macOS, Cocoa must run on the process's main thread, so the game itself
// runs on another goroutine (the same pattern as Kaiju's main.darwin.go).
func main() {
	runtime.LockOSThread()
	go func() {
		run()
		windowing.CocoaStopApp() // teardown is done; leave the Cocoa run loop
	}()
	windowing.CocoaRunApp()
}
