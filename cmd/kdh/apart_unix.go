//go:build !windows

package main

import "syscall"

// Apart keeps the window open when this command ends, also after Ctrl-C or
// when somebody closes the terminal.
func apart() *syscall.SysProcAttr { return &syscall.SysProcAttr{Setsid: true} }
