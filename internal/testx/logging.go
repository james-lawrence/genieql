package testx

import (
	"io"
	"log"
	"os"
	"testing"

	"github.com/mattn/go-isatty"
)

// Logging enable logging if stdout terminal is a tty.
// generally this means running go test with -v.
func Logging() {
	log.SetFlags(log.Lshortfile | log.Ldate | log.LUTC)
	log.SetOutput(os.Stderr)

	if isatty.IsTerminal(os.Stdout.Fd()) || testing.Verbose() {
		return
	}

	log.SetOutput(io.Discard)
}

func MaybePanic(err error) {
	if err != nil {
		panic(err)
	}
}
