package goterm

import (
	"bufio"
	"bytes"
	"os"
	"testing"
)

func TestFlushWithoutTerminal(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()

	stdout, output, screen := os.Stdout, Output, Screen
	defer func() { os.Stdout, Output, Screen = stdout, output, screen }()
	os.Stdout = w
	var buf bytes.Buffer
	Output = bufio.NewWriter(&buf)
	Screen = new(bytes.Buffer)

	Println("first")
	Println("second")
	Flush()
	if got := buf.String(); got != "first\nsecond\n" {
		t.Errorf("flushed %q, want both lines", got)
	}
	if Screen.Len() != 0 {
		t.Error("screen still contains flushed text")
	}
}
