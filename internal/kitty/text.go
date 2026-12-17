// SPDX-License-Identifier: MPL-2.0
package kitty

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

func Sized(text string, s int) string {
	var b strings.Builder
	for len(text) > 0 {
		n := min(len(text), 4096)
		for n < len(text) && !utf8.RuneStart(text[n]) {
			n--
		}
		fmt.Fprintf(&b, "\x1b]66;s=%d;%s\x07", s, text[:n])
		text = text[n:]
	}
	b.WriteString(strings.Repeat("\n", s))
	return b.String()
}

func Bold(text string) string {
	return "\x1b[1m" + text + "\x1b[22m"
}

func Strikethrough(text string) string {
	return "\x1b[9m" + text + "\x1b[29m"
}

func Italic(text string) string {
	return "\x1b[3m" + text + "\x1b[23m"
}

func Color(text string, r, g, b uint8) string {
	return fmt.Sprintf("\x1b[38;2;%d;%d;%dm%s\x1b[39m", r, g, b, text)
}
