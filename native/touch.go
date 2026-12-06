package main

import (
	"encoding/binary"
	"io"
	"os"
	"time"
)

// PW3 armv7 input_event: timeval (8 bytes), type, code, signed value.
func touched(r io.Reader) bool {
	var event [16]byte
	for {
		if _, err := io.ReadFull(r, event[:]); err != nil {
			return false
		}
		if binary.LittleEndian.Uint16(event[8:10]) == 1 &&
			binary.LittleEndian.Uint16(event[10:12]) == 330 &&
			binary.LittleEndian.Uint32(event[12:]) == 1 {
			return true
		}
	}
}

func exitTap() bool {
	f, err := os.Open("/dev/input/event1")
	if err != nil {
		return false
	}
	defer f.Close()
	result := make(chan bool, 1)
	go func() { result <- touched(f) }()
	select {
	case hit := <-result:
		return hit
	case <-time.After(5 * time.Second):
		return false
	}
}
