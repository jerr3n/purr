package kitty

import (
	"bytes"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"golang.org/x/term"
)

func GetFontSize() (string, error) {
	tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
	if err != nil {
		return "", err
	}
	defer tty.Close()
	old, err := term.MakeRaw(int(tty.Fd()))
	if err != nil {
		return "", err
	}
	defer term.Restore(int(tty.Fd()), old)
	name := hex.EncodeToString([]byte("kitty-query-font_size"))
	if _, err := fmt.Fprintf(tty, "\x1bP+q%s\x1b\\\x1b[c", name); err != nil {
		return "", err
	}
	tty.SetReadDeadline(time.Now().Add(time.Second))
	var buf []byte
	tmp := make([]byte, 256)
	for {
		n, err := tty.Read(tmp)
		buf = append(buf, tmp[:n]...)
		// DA1 reply looks like ESC [ ? ... c
		if i := bytes.Index(buf, []byte("\x1b[?")); i >= 0 && bytes.IndexByte(buf[i:], 'c') >= 0 {
			break
		}
		if err != nil {
			return "", fmt.Errorf("no reply from terminal: %w", err)
		}
	}
	s := string(buf)
	start := strings.Index(s, "\x1bP1+r")
	s = s[start+len("\x1bP1+r"):]
	end := strings.Index(s, "\x1b\\")
	if end < 0 {
		return "", errors.New("malformed reply")
	}
	_, val, ok := strings.Cut(s[:end], "=")
	if !ok {
		return "", errors.New("reply missing value")
	}
	decoded, err := hex.DecodeString(val)
	return string(decoded), err
}
