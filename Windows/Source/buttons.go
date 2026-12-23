package main

import (
	"errors"
	"fmt"
	"time"
)

var timeout = errors.New("timeout")
var ids = []byte{0x53, 0x56, 0xc3}
var names = []string{"Previous desktop", "Next desktop", "Show desktop"}

type link interface {
	send([]byte) error
	read(uint32) ([]byte, error)
}
type mouse struct {
	dev             link
	index, sw, held byte
	owned           []byte
}

func (m *mouse) call(i, fn byte, args ...byte) ([]byte, error) {
	m.sw = m.sw%15 + 1
	t := fn<<4 | m.sw
	p := make([]byte, 20)
	copy(p, []byte{17, 255, i, t})
	copy(p[4:], args)
	if e := m.dev.send(p); e != nil {
		return nil, e
	}
	end := time.Now().Add(1600 * time.Millisecond)
	for time.Now().Before(end) {
		b, e := m.dev.read(160)
		if e == timeout {
			continue
		}
		if e != nil {
			return nil, e
		}
		if len(b) < 20 || b[0] != 17 || (b[1] != 255 && b[1] != 0) {
			continue
		}
		if (b[2] == 255 || b[2] == 143) && b[3] == i && b[4] == t {
			return nil, fmt.Errorf("HID++ error %02x", b[5])
		}
		if b[2] == i && b[3] == t {
			return b[4:], nil
		}
	}
	return nil, fmt.Errorf("No HID++ reply for index %d function %d. Wake the mouse and retry", i, fn)
}
func (m *mouse) flags(id byte) (byte, error) {
	b, e := m.call(m.index, 2, 0, id)
	if e != nil {
		return 0, e
	}
	if b[0] != 0 || b[1] != id {
		return 0, errors.New("Unexpected button ID")
	}
	return b[2], nil
}
func (m *mouse) divert(id byte, on bool) error {
	f := byte(2)
	if on {
		f = 3
	}
	if _, e := m.call(m.index, 3, 0, id, f, 0, 0); e != nil {
		return e
	}
	got, e := m.flags(id)
	if e != nil {
		return e
	}
	if (got&1 != 0) != on {
		return errors.New("Button change unconfirmed")
	}
	return nil
}
func (m *mouse) start(probe bool) error {
	b, e := m.call(0, 0, 0x1b, 4)
	if e != nil {
		return e
	}
	if b[0] == 0 {
		return errors.New("No HID++ Controls V4")
	}
	m.index = b[0]
	for _, id := range ids {
		f, e := m.flags(id)
		if e != nil {
			return e
		}
		if f&0x55 != 0 {
			return errors.New("Button already diverted. Close other mouse tools and power-cycle the mouse")
		}
	}
	if probe {
		return nil
	}
	for _, id := range ids {
		m.owned = append(m.owned, id)
		if e := m.divert(id, true); e != nil {
			return e
		}
	}
	return nil
}
func (m *mouse) stop() error {
	var err error
	for len(m.owned) > 0 {
		i := len(m.owned) - 1
		if e := m.divert(m.owned[i], false); e != nil {
			err = e
		}
		m.owned = m.owned[:i]
	}
	m.held = 0
	return err
}
func (m *mouse) presses(p []byte) []int {
	if len(p) < 12 || p[0] != 17 || (p[1] != 255 && p[1] != 0) || p[2] != m.index || p[3] != 0 {
		return nil
	}
	var held byte
	for j := 4; j < 12; j += 2 {
		for n, id := range ids {
			if p[j] == 0 && p[j+1] == id {
				held |= 1 << n
			}
		}
	}
	var r []int
	for n := range ids {
		if (held&^m.held)&(1<<n) != 0 {
			r = append(r, n)
		}
	}
	m.held = held
	return r
}
func chord(n int) []uint16 {
	if n == 2 {
		return []uint16{0x5b, 0x44}
	}
	return []uint16{0x5b, 0x11, []uint16{0x25, 0x27}[n]}
}
