package main

import (
	"runtime"
	"sync"
	"syscall"
	"unsafe"
)

var hwnd, label, start, probe, stop, instance uintptr
var cancel chan struct{}
var closing bool
var lock sync.Mutex
var latest string

func u(s string) *uint16       { p, _ := syscall.UTF16PtrFromString(s); return p }
func text(h uintptr, s string) { user.NewProc("SetWindowTextW").Call(h, uintptr(unsafe.Pointer(u(s)))) }
func post(s string, done bool) {
	lock.Lock()
	latest = s
	lock.Unlock()
	var n uintptr
	if done {
		n = 1
	}
	user.NewProc("PostMessageW").Call(hwnd, 0x8001, n, 0)
}
func run(test bool, quit <-chan struct{}) {
	d, e := openDevice()
	if e != nil {
		post(e.Error(), true)
		return
	}
	m := mouse{dev: d}
	message := "Stopped. Mouse buttons released."
	defer func() {
		if m.stop() != nil {
			message += "  Release unconfirmed. Power-cycle the mouse."
		}
		syscall.CloseHandle(d.h)
		post(message, true)
	}()
	if e = m.start(test); e != nil {
		message = e.Error()
		return
	}
	if test {
		message = "Bluetooth verified. All three buttons responded. Click Start to enable shortcuts."
		return
	}
	post("Running. Keep this window open or minimized.", false)
	for {
		select {
		case <-quit:
			return
		default:
		}
		p, e := d.read(180)
		if e == timeout {
			continue
		}
		if e != nil {
			message = "Disconnected. Reconnect and click Start."
			return
		}
		for _, n := range m.presses(p) {
			if err := shortcut(n); err != nil {
				message = err.Error()
				return
			}
			post("Running   /   "+names[n], false)
		}
	}
}
func enable(h uintptr, on bool) {
	var n uintptr
	if on {
		n = 1
	}
	user.NewProc("EnableWindow").Call(h, n)
}
func end() {
	if cancel == nil {
		return
	}
	select {
	case <-cancel:
		return
	default:
		close(cancel)
	}
	text(label, "Releasing mouse buttons...")
	enable(stop, false)
}
func proc(h uintptr, msg uint32, w, l uintptr) uintptr {
	switch msg {
	case 0x111:
		switch w & 65535 {
		case 1, 2:
			if cancel == nil {
				cancel = make(chan struct{})
				enable(probe, false)
				enable(start, false)
				enable(stop, true)
				text(label, "Checking Bluetooth mouse...")
				go run(w&65535 == 2, cancel)
			}
		case 4:
			if cancel != nil {
				text(label, "Stop button handling before opening Mouse Studio.")
				return 0
			}
			if e := showStudio(); e != nil {
				text(label, e.Error())
			} else {
				text(label, "Mouse Studio opened locally. Close the browser tab before starting button handling.")
			}
		case 3:
			end()
		}
		return 0
	case 0x8001:
		lock.Lock()
		s := latest
		lock.Unlock()
		text(label, s)
		if w == 1 {
			cancel = nil
			enable(start, true)
			enable(probe, true)
			enable(stop, false)
			if closing {
				user.NewProc("DestroyWindow").Call(h)
			}
		}
		return 0
	case 0x10:
		if cancel != nil {
			closing = true
			end()
		} else {
			user.NewProc("DestroyWindow").Call(h)
		}
		return 0
	case 2:
		if studio != nil {
			studio.Close()
		}
		user.NewProc("PostQuitMessage").Call(0)
		return 0
	}
	r, _, _ := user.NewProc("DefWindowProcW").Call(h, uintptr(msg), w, l)
	return r
}

type windowClass struct {
	Style                              uint32
	Proc                               uintptr
	ClassExtra, WinExtra               int32
	Instance, Icon, Cursor, Background uintptr
	Menu, Name                         *uint16
}

func create(kind, title string, style, x, y, width, height, parent, id uintptr) uintptr {
	h, _, err := user.NewProc("CreateWindowExW").Call(0, uintptr(unsafe.Pointer(u(kind))), uintptr(unsafe.Pointer(u(title))), style, x, y, width, height, parent, id, instance, 0)
	if h == 0 {
		panic(err)
	}
	if parent != 0 {
		font, _, _ := dll("gdi32").NewProc("GetStockObject").Call(17)
		user.NewProc("SendMessageW").Call(h, 0x30, font, 1)
	}
	return h
}
func main() {
	runtime.LockOSThread()
	if unsafe.Sizeof(input{}) != 40 {
		panic("64-bit Windows required")
	}
	instance, _, _ = kernel.NewProc("GetModuleHandleW").Call(0)
	cursor, _, _ := user.NewProc("LoadCursorW").Call(0, 32512)
	wc := windowClass{Proc: syscall.NewCallback(proc), Instance: instance, Cursor: cursor, Background: 16, Name: u("MXSpacesBluetooth")}
	r, _, e := user.NewProc("RegisterClassW").Call(uintptr(unsafe.Pointer(&wc)))
	if r == 0 {
		panic(e)
	}
	hwnd = create("MXSpacesBluetooth", "MX Spaces   /   Windows", 0x00ca0000, 0x80000000, 0x80000000, 510, 396, 0, 0)
	create("STATIC", "MX Master 3S   /   Bluetooth\r\n\r\nRear button                 Previous desktop      Win + Ctrl + Left\r\nFront button                Next desktop             Win + Ctrl + Right\r\nThumb rest                 Show desktop           Win + D\r\nThumb wheel              Native horizontal scrolling", 0x50000000, 22, 21, 452, 122, hwnd, 0)
	label = create("STATIC", "Stopped. Pair the mouse and close other mouse tools. Use Check connection before starting.", 0x50000000, 22, 157, 449, 78, hwnd, 0)
	start = create("BUTTON", "Start", 0x50010000, 22, 248, 113, 34, hwnd, 1)
	probe = create("BUTTON", "Check connection", 0x50010000, 149, 248, 185, 34, hwnd, 2)
	stop = create("BUTTON", "Stop", 0x50010000, 348, 248, 118, 34, hwnd, 3)
	enable(stop, false)
	create("BUTTON", "Open Mouse Studio", 0x50010000, 22, 294, 444, 34, hwnd, 4)
	user.NewProc("ShowWindow").Call(hwnd, 1)
	var message [6]uint64
	for {
		r, _, _ := user.NewProc("GetMessageW").Call(uintptr(unsafe.Pointer(&message)), 0, 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		user.NewProc("TranslateMessage").Call(uintptr(unsafe.Pointer(&message)))
		user.NewProc("DispatchMessageW").Call(uintptr(unsafe.Pointer(&message)))
	}
}
