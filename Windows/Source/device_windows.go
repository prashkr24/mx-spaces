package main

import (
	"errors"
	"fmt"
	"runtime"
	"syscall"
	"unsafe"
)

func dll(name string) *syscall.LazyDLL {
	// Resolve Windows system DLLs by absolute path.
	root := make([]uint16, 32768)
	n, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetSystemDirectoryW").Call(uintptr(unsafe.Pointer(&root[0])), uintptr(len(root)))
	if n == 0 || n >= uintptr(len(root)) {
		panic("Windows system directory not found")
	}
	return syscall.NewLazyDLL(syscall.UTF16ToString(root) + "\\" + name + ".dll")
}

var kernel = dll("kernel32")
var user = dll("user32")
var hid = dll("hid")
var cfg = dll("cfgmgr32")

type device struct{ h syscall.Handle }

func paths() ([]string, error) {
	var guid [4]uint32
	hid.NewProc("HidD_GetHidGuid").Call(uintptr(unsafe.Pointer(&guid)))
	var size uint32
	r, _, _ := cfg.NewProc("CM_Get_Device_Interface_List_SizeW").Call(uintptr(unsafe.Pointer(&size)), uintptr(unsafe.Pointer(&guid)), 0, 0)
	if r != 0 || size == 0 || size > 1<<24 {
		return nil, errors.New("Cannot list HID devices")
	}
	data := make([]uint16, size)
	r, _, _ = cfg.NewProc("CM_Get_Device_Interface_ListW").Call(uintptr(unsafe.Pointer(&guid)), 0, uintptr(unsafe.Pointer(&data[0])), uintptr(size), 0)
	if r != 0 {
		return nil, errors.New("Device list changed. Retry")
	}
	var list []string
	for i := 0; i < len(data) && data[i] != 0; {
		j := i
		for j < len(data) && data[j] != 0 {
			j++
		}
		list = append(list, syscall.UTF16ToString(data[i:j]))
		i = j + 1
	}
	return list, nil
}
func valid(h syscall.Handle) bool {
	attr := struct {
		Size                    uint32
		Vid, Pid, Revision, Pad uint16
	}{Size: 12}
	r, _, _ := hid.NewProc("HidD_GetAttributes").Call(uintptr(h), uintptr(unsafe.Pointer(&attr)))
	if byte(r) == 0 || attr.Vid != 0x46d || attr.Pid != 0xb034 {
		return false
	}
	var data uintptr
	r, _, _ = hid.NewProc("HidD_GetPreparsedData").Call(uintptr(h), uintptr(unsafe.Pointer(&data)))
	if byte(r) == 0 {
		return false
	}
	defer hid.NewProc("HidD_FreePreparsedData").Call(data)
	var caps [32]uint16
	r, _, _ = hid.NewProc("HidP_GetCaps").Call(data, uintptr(unsafe.Pointer(&caps)))
	return uint32(r) == 0x110000 && caps[1] >= 0xff00 && caps[2] == 20 && caps[3] == 20
}
func openDevice() (*device, error) {
	list, e := paths()
	if e != nil {
		return nil, e
	}
	var selected string
	for _, p := range list {
		name, e := syscall.UTF16PtrFromString(p)
		if e != nil {
			continue
		}
		h, e := syscall.CreateFile(name, 0, 3, nil, 3, 0, 0)
		if e != nil {
			continue
		}
		ok := valid(h)
		syscall.CloseHandle(h)
		if !ok {
			continue
		}
		if selected != "" {
			return nil, errors.New("Multiple matching devices. Connect just one Bluetooth 3S")
		}
		selected = p
	}
	if selected == "" {
		return nil, errors.New("No Bluetooth MX Master 3S (046D B034) vendor interface. Pair it in Windows and wake the mouse")
	}
	name, _ := syscall.UTF16PtrFromString(selected)
	h, e := syscall.CreateFile(name, syscall.GENERIC_READ|syscall.GENERIC_WRITE, 3, nil, 3, syscall.FILE_FLAG_OVERLAPPED, 0)
	if e != nil {
		return nil, fmt.Errorf("Cannot open mouse. Close Mouse Studio and other tools. %w", e)
	}
	if !valid(h) {
		syscall.CloseHandle(h)
		return nil, errors.New("Device changed. Retry")
	}
	return &device{h}, nil
}
func (d *device) transfer(buf []byte, write bool, ms uint32) error {
	event, _, err := kernel.NewProc("CreateEventW").Call(0, 1, 0, 0)
	if event == 0 {
		return err
	}
	defer syscall.CloseHandle(syscall.Handle(event))
	ov := &syscall.Overlapped{HEvent: syscall.Handle(event)}
	var pin runtime.Pinner
	pin.Pin(ov)
	pin.Pin(&buf[0])
	defer pin.Unpin()
	var count uint32
	var e error
	if write {
		e = syscall.WriteFile(d.h, buf, &count, ov)
	} else {
		e = syscall.ReadFile(d.h, buf, &count, ov)
	}
	if e != nil && e != syscall.ERROR_IO_PENDING {
		return e
	}
	w, waitErr := syscall.WaitForSingleObject(ov.HEvent, ms)
	if w != 0 {
		syscall.CancelIoEx(d.h, ov)
	}
	r, _, err := kernel.NewProc("GetOverlappedResult").Call(uintptr(d.h), uintptr(unsafe.Pointer(ov)), uintptr(unsafe.Pointer(&count)), 1)
	if r == 0 {
		if waitErr != nil {
			return waitErr
		}
		if w == 258 && err == syscall.ERROR_OPERATION_ABORTED {
			return timeout
		}
		return err
	}
	if count != uint32(len(buf)) {
		return errors.New("Incomplete Bluetooth report")
	}
	return nil
}
func (d *device) send(b []byte) error { return d.transfer(b, true, 1500) }
func (d *device) read(ms uint32) ([]byte, error) {
	b := make([]byte, 20)
	return b, d.transfer(b, false, ms)
}

// INPUT on 64-bit Windows is 40 bytes. No keyboard or mouse hooks are installed.
type input struct {
	Kind, Padding    uint32
	VK, Scan         uint16
	Flags, Time, Pad uint32
	Extra, Tail      uintptr
}

func shortcut(n int) error {
	var events []input
	keys := chord(n)
	for _, v := range keys {
		k := input{Kind: 1, VK: v}
		if v == 0x5b || v == 0x25 || v == 0x27 {
			k.Flags = 1
		}
		events = append(events, k)
	}
	for i := len(keys) - 1; i >= 0; i-- {
		k := events[i]
		k.Flags |= 2
		events = append(events, k)
	}
	count, _, _ := user.NewProc("SendInput").Call(uintptr(len(events)), uintptr(unsafe.Pointer(&events[0])), unsafe.Sizeof(input{}))
	runtime.KeepAlive(events)
	if count != uintptr(len(events)) {
		return errors.New("Windows blocked the shortcut. Try a regular desktop window")
	}
	return nil
}
