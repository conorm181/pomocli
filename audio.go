package main

import (
	"syscall"
	"time"
)

var beepProc = syscall.NewLazyDLL("kernel32.dll").NewProc("Beep")

func playWorkDone() {
	go func() {
		beepProc.Call(523, 150) // C5
		beepProc.Call(659, 150) // E5
		beepProc.Call(784, 250) // G5
	}()
}

func playBreakDone() {
	go func() {
		beepProc.Call(440, 200) // A4
		time.Sleep(80 * time.Millisecond)
		beepProc.Call(523, 200) // C5
	}()
}
