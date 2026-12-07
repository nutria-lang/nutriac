package main

import "syscall"

const (
	replGetTermios = syscall.TCGETS
	replSetTermios = syscall.TCSETS
)
