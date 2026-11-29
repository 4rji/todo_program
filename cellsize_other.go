//go:build !linux && !darwin

package main

func terminalCellSize() (int, int) { return 10, 20 }
