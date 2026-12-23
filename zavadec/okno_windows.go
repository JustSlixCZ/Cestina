package main

import (
	"syscall"
	"unsafe"
)

var k32 = syscall.NewLazyDLL("kernel32.dll")

func api(jm string, a ...uintptr) uintptr {
	r, _, _ := k32.NewProc(jm).Call(a...)
	return r
}

func vlastniOkno() bool {
	var ids [2]uint32
	return api("GetConsoleProcessList", uintptr(unsafe.Pointer(&ids[0])), 2) == 1
}

func pripravTerminal() {
	h, _ := syscall.GetStdHandle(syscall.STD_OUTPUT_HANDLE)
	var m uint32
	if syscall.GetConsoleMode(h, &m) == nil {
		api("SetConsoleMode", uintptr(h), uintptr(m|4))
	}
}

func obnovTerminal() {}

type udalost struct {
	typ     uint16
	_       uint16
	dolu    int32
	opakuj  uint16
	klavesa uint16
	sken    uint16
	znak    uint16
	stav    uint32
}

func klavesa(cekat bool) V {
	h, _ := syscall.GetStdHandle(syscall.STD_INPUT_HANDLE)
	for {
		var n uint32
		if api("GetNumberOfConsoleInputEvents", uintptr(h), uintptr(unsafe.Pointer(&n))) == 0 || n == 0 && !cekat {
			return nil
		}
		var u udalost
		if api("ReadConsoleInputW", uintptr(h), uintptr(unsafe.Pointer(&u)), 1, uintptr(unsafe.Pointer(&n))) == 0 {
			return nil
		}
		if u.typ != 1 || u.dolu == 0 {
			continue
		}
		switch u.klavesa {
		case 0x25:
			return "vlevo"
		case 0x26:
			return "nahoru"
		case 0x27:
			return "vpravo"
		case 0x28:
			return "dolů"
		case 0x2e:
			return "delete"
		}
		if u.znak != 0 {
			return klavesaZeSekvence([]byte(string(rune(u.znak))))
		}
	}
}

func pipni(f, ms int64) { api("Beep", uintptr(f), uintptr(ms)) }

func velikostOkna() (int, int) {
	h, _ := syscall.GetStdHandle(syscall.STD_OUTPUT_HANDLE)
	var b [11]int16
	if api("GetConsoleScreenBufferInfo", uintptr(h), uintptr(unsafe.Pointer(&b[0]))) == 0 {
		return 80, 25
	}
	return int(b[7]-b[5]) + 1, int(b[8]-b[6]) + 1
}
