package main

import "syscall"

const (
	replGetTermios = syscall.TIOCGETA
	replSetTermios = syscall.TIOCSETA
)
