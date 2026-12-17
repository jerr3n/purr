// SPDX-License-Identifier: MPL-2.0
package kitty

import (
	"encoding/base64"
	"fmt"
	"strings"
)

func Image(img []byte) string {
	encoded := base64.StdEncoding.EncodeToString(img)
	var b strings.Builder
	for i := 0; i < len(encoded); i += 4096 {
		cur := encoded[i:min(i+4096, len(encoded))]
		end := i+4096 >= len(encoded)
		switch {
		case i == 0 && end:
			fmt.Fprintf(&b, "\x1b_Ga=T,f=100;%s\x1b\\", cur)
		case i == 0:
			fmt.Fprintf(&b, "\x1b_Ga=T,f=100,m=1;%s\x1b\\", cur)
		case end:
			fmt.Fprintf(&b, "\x1b_Gm=0;%s\x1b\\", cur)
		default:
			fmt.Fprintf(&b, "\x1b_Gm=1;%s\x1b\\", cur)
		}
	}
	return b.String()
}
