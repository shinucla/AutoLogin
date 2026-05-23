//go:build windows

package main

import (
	"bufio"
	"fmt"
	"os"
)

func pauseBeforeExit() {
	fmt.Println()
	fmt.Print("Press Enter to exit...")
	_, _ = bufio.NewReader(os.Stdin).ReadBytes('\n')
}
