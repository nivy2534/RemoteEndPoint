package system

import "os/exec"

func Shutdown() error {
	cmd := exec.Command("shutdown", "/s", "/t", "0")
	return cmd.Run()
}
