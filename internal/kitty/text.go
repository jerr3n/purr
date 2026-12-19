// SPDX-License-Identifier: MPL-2.0
package kitty

import (
	"fmt"
	"math"
	"strings"
	"unicode/utf8"
)

func Sized(text string, s float64) string {
	var b strings.Builder
	var n int
	var d int = 8
	sC := math.Ceil(s)

	if math.Floor(s) != s {
		// has to stay btwn 1-7
		tmp := s / sC
		n = int(math.Round(tmp * float64(d)))
		for len(text) > 0 {
			l := min(len(text), 4096)
			for l < len(text) && !utf8.RuneStart(text[l]) {
				l--
			}
			fmt.Fprintf(&b, "\x1b]66;s=%d:n=%d:d=%d;%s\x07", int(sC), n, d, text[:l])
			text = text[l:]
		}
	} else {
		for len(text) > 0 {
			l := min(len(text), 4096)
			for l < len(text) && !utf8.RuneStart(text[l]) {
				l--
			}
			fmt.Fprintf(&b, "\x1b]66;s=%d;%s\x07", int(s), text[:l])
			text = text[l:]
		}
	}
	b.WriteString(strings.Repeat("\n", int(sC)))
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
