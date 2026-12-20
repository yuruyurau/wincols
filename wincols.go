package main

import (
	"fmt"
	"os"
	"strconv"
	"syscall"
	"unsafe"
)

type rect struct {
	Left, Top, Right, Bottom int32
}

func main() {
	charWidth := 11.0

	if len(os.Args) > 1 {
		if v, err := strconv.ParseFloat(os.Args[1], 64); err == nil && v > 0 {
			charWidth = v
		}
	}

	user32 := syscall.NewLazyDLL("user32.dll")

	setDpi := user32.NewProc("SetProcessDpiAwarenessContext")
	setDpi.Call(^uintptr(3))

	getForegroundWindow := user32.NewProc("GetForegroundWindow")
	getClientRect := user32.NewProc("GetClientRect")

	hwnd, _, _ := getForegroundWindow.Call()

	var r rect
	getClientRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))

	width := float64(r.Right - r.Left)
	cols := int(width / charWidth)

	if cols > 0 {
		fmt.Print(cols)
	}
}
