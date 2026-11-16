// SPDX-License-Identifier: MPL-2.0
package kitty

import (
	"bufio"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"
)

func Sized(text string, s int, w io.Writer) {
	writer := bufio.NewWriter(w)
	defer writer.Flush()
	for len(text) > 0 {
		n := min(len(text), 4096)
		for n < len(text) && !utf8.RuneStart(text[n]) {
			n--
		}
		fmt.Fprintf(writer, "\x1b]66;s=%d;%s\x07", s, text[:n])
		text = text[n:]
	}
	writer.WriteString(strings.Repeat("\n", s))
}
