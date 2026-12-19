// SPDX-License-Identifier: MPL-2.0
package markdown

import (
	"fmt"

	"github.com/jerr3n/purr/internal/kitty"
	"github.com/jerr3n/purr/internal/util"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/text"
)

var md = goldmark.New(goldmark.WithExtensions(extension.GFM))

func plainText(n ast.Node, src []byte) string {
	if t, ok := n.(*ast.Text); ok {
		return string(t.Value(src))
	}
	s := ""
	for c := n.FirstChild(); c != nil; c = c.NextSibling() {
		s += plainText(c, src)
	}
	return s
}

func renderNode(n ast.Node, src []byte) {
	switch node := n.(type) {
	case *ast.Heading:
		l := node.Level
		p := 0.0
		switch l {
		case 1:
			p = util.H1
		case 2:
			p = util.H2
		case 3:
			p = util.H3
		case 4:
			p = util.H4
		case 5:
			p = util.H5
		case 6:
			p = util.H6
		}
		t := plainText(node, src)
		fmt.Print(kitty.Sized(t, p))
	case *ast.Text:
		fmt.Print(plainText(node, src))
		if node.SoftLineBreak() {
			fmt.Print(" ")
		} else if node.HardLineBreak() {
			fmt.Print("\n")
		}
	case *ast.Paragraph:
		for c := n.FirstChild(); c != nil; c = c.NextSibling() {
			renderNode(c, src)
		}
		print("\n\n")
	default:
		for c := n.FirstChild(); c != nil; c = c.NextSibling() {
			renderNode(c, src)
		}
	}
}

func Render(src []byte) {
	doc := md.Parser().Parse(text.NewReader(src))
	//doc.Dump(src, 0)
	renderNode(doc, src)

}
