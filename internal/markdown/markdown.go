// SPDX-License-Identifier: MPL-2.0
package markdown

import (
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/text"
)

var md = goldmark.New(goldmark.WithExtensions(extension.GFM))

func Render(src []byte) {
	doc := md.Parser().Parse(text.NewReader(src))
	doc.Dump(src, 0)
	
}
