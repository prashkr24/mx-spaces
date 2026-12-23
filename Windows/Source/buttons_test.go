package main

import (
	"errors"
	"testing"
)

type fake struct {
	flags [256]byte
	next  []byte
	fail  byte
}

func (f *fake) send(p []byte) error {
	if len(p) != 20 || p[0] != 17 || p[1] != 255 {
		return errors.New("frame")
	}
	r := append([]byte(nil), p...)
	f.next = r
	if p[2] == 0 && p[4] == 27 && p[5] == 4 {
		r[4] = 9
		return nil
	}
	id := p[5]
	if p[2] != 9 || p[4] != 0 {
		return errors.New("index")
	}
	switch p[3] >> 4 {
	case 2:
		r[6] = f.flags[id]
	case 3:
		if p[7] != 0 || p[8] != 0 || p[6]&2 == 0 {
			return errors.New("bad flags")
		}
		if id == f.fail && p[6] == 3 {
			r[2] = 255
			r[3] = 9
			r[4] = p[3]
			r[5] = 2
			return nil
		}
		f.flags[id] = p[6] & 1
	default:
		return errors.New("fn")
	}
	return nil
}
func (f *fake) read(ms uint32) ([]byte, error) { return f.next, nil }
func TestButtons(t *testing.T) {
	f := &fake{}
	m := mouse{dev: f}
	if m.start(true) != nil || len(m.owned) != 0 {
		t.Fatal("probe")
	}
	if e := m.start(false); e != nil {
		t.Fatal(e)
	}
	p := []byte{17, 255, 9, 0, 0, 0, 0, 0, 0, 0, 0, 0}
	for i, id := range ids {
		p[5] = id
		v := m.presses(p)
		if len(v) != 1 || v[0] != i || len(m.presses(p)) != 0 {
			t.Fatal("press")
		}
		p[5] = 0
		m.presses(p)
	}
	if m.stop() != nil || f.flags != [256]byte{} {
		t.Fatal("restore")
	}
	f.fail = 86
	if m.start(false) == nil || m.stop() != nil || f.flags != [256]byte{} {
		t.Fatal("partial failure")
	}
	f.flags[195] = 1
	if m.start(false) == nil || len(m.owned) > 0 {
		t.Fatal("conflict")
	}
	if chord(0)[2] != 37 || chord(1)[2] != 39 || chord(2)[1] != 68 {
		t.Fatal("keys")
	}
}
