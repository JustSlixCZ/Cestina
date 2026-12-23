//go:build !windows

package main

import (
	"os"
	"syscall"
	"unsafe"
)

func vlastniOkno() bool { return false }
func pripravTerminal()  {}

var puvodni *syscall.Termios

func ioctl(fd, co uintptr, p unsafe.Pointer) bool {
	_, _, e := syscall.Syscall(syscall.SYS_IOCTL, fd, co, uintptr(p))
	return e == 0
}

func surovy(cekat bool) {
	var t syscall.Termios
	if !ioctl(0, syscall.TCGETS, unsafe.Pointer(&t)) {
		return
	}
	if puvodni == nil {
		q := t
		puvodni = &q
	}
	t.Lflag &^= syscall.ICANON | syscall.ECHO | syscall.ISIG
	t.Cc[syscall.VTIME] = 0
	t.Cc[syscall.VMIN] = 0
	if cekat {
		t.Cc[syscall.VMIN] = 1
	}
	ioctl(0, syscall.TCSETS, unsafe.Pointer(&t))
}

func obnovTerminal() {
	if puvodni != nil {
		ioctl(0, syscall.TCSETS, unsafe.Pointer(puvodni))
		puvodni = nil
	}
}

func klavesa(cekat bool) V {
	surovy(cekat)
	defer obnovTerminal()
	b := make([]byte, 8)
	n, _ := os.Stdin.Read(b)
	if n <= 0 {
		return nil
	}
	return klavesaZeSekvence(b[:n])
}

func pipni(f, ms int64) { pisText("\a") }

func velikostOkna() (int, int) {
	var w [4]uint16
	if ioctl(1, syscall.TIOCGWINSZ, unsafe.Pointer(&w)) && w[1] > 0 {
		return int(w[1]), int(w[0])
	}
	return 80, 25
}
