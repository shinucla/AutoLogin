//go:build windows

package wow

import "time"

// Fixed pause between preparing a target (focus, move cursor, change field) and the action (click, type, key).
const preActionWait = 1 * time.Second

func waitPreAction() {
	time.Sleep(preActionWait)
}
