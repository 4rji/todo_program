package main

import (
	"fmt"
	"os/exec"
	"strings"
)

func kittyPreview(key imageKey, path string) (imageMsg, bool) {
	cellW, cellH := terminalCellSize()
	size := fmt.Sprintf("%d,1,%d,%d", key.width, key.width*cellW, cellH)
	out, err := exec.Command("kitten", "icat", "--stdin=no", "--transfer-mode=stream",
		"--unicode-placeholder", "--passthrough=none", "--align=left", "--fit=width",
		"--use-window-size="+size, path).Output()
	if err != nil {
		return imageMsg{}, false
	}
	// icat emits the bitmap once, then a grid of Unicode placeholders. Give
	// each row the image's foreground color so it also works after scrolling.
	data := strings.TrimLeft(string(out), "\r")
	var upload strings.Builder
	for strings.HasPrefix(data, "\x1b_G") {
		command, rest, ok := strings.Cut(data, "\x1b\\")
		if !ok {
			return imageMsg{}, false
		}
		upload.WriteString(command + "\x1b\\")
		data = rest
	}
	data = strings.TrimLeft(data, "\r")
	color, grid, ok := strings.Cut(data, "m")
	if !ok || upload.Len() == 0 || !strings.HasPrefix(color, "\x1b[38") {
		return imageMsg{}, false
	}
	grid = strings.TrimSuffix(strings.TrimRight(grid, "\r\n"), "\x1b[39m")
	rows := strings.Split(grid, "\n")
	for i, row := range rows {
		row = strings.Trim(row, "\r")
		if !strings.HasPrefix(row, "\U0010eeee") || strings.ContainsAny(row, "\r\x1b") {
			return imageMsg{}, false
		}
		rows[i] = color + "m" + row + "\x1b[39m"
	}
	return imageMsg{key: key, output: strings.Join(rows, "\n"), upload: upload.String()}, true
}
