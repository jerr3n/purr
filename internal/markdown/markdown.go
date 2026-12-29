// SPDX-License-Identifier: MPL-2.0
package markdown

import (
	"fmt"
	"strings"

	"github.com/jerr3n/purr/internal/kitty"
	"github.com/jerr3n/purr/internal/util"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/text"
)

var md = goldmark.New(goldmark.WithExtensions(extension.GFM))
var syms = []string{"c", "xc", "l", "xl", "x", "ix", "v", "iv", "i"}
var vals = []int{100, 90, 50, 40, 10, 9, 5, 4, 1}
var bullets = []string{"•", "◦", "▪", "▫"}

func romanize(num int) string {
	r := ""
	for i := 0; i < len(vals); i++ {
		for num >= vals[i] {
			r += syms[i]
			num -= vals[i]
		}
	}
	return r
}

func countListDepth(n ast.Node) int {
	count := 0
	for p := n.Parent(); p != nil; p = p.Parent() {
		switch p.(type) {
		case *ast.List:
			count++
		}
	}
	return count
}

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
		switch n.Parent().(type) {
		case *ast.ListItem:
			fmt.Print("\n")
		default:
			fmt.Print("\n\n")
		}
	case *ast.TextBlock:
		for c := n.FirstChild(); c != nil; c = c.NextSibling() {
			renderNode(c, src)
		}
		fmt.Print("\n")
	case *ast.List:
		num := node.Start
		depth := countListDepth(n)
		for c := n.FirstChild(); c != nil; c = c.NextSibling() {
			spaces := strings.Repeat("\t", depth)
			fmt.Print(spaces)
			if !node.IsOrdered() {
				fmt.Print(bullets[depth%len(bullets)])
				fmt.Print(" ")
			} else {
				marker := node.Marker
				if depth%3 == 1 {
					char := 'a' + (num - 1)
					fmt.Printf("%c%c ", char, marker)
				} else if depth%3 == 2 {
					r := romanize(num)
					fmt.Printf("%s%c ", r, marker)
				} else {
					fmt.Printf("%d%c ", num, marker)
				}
			}
			num++
			renderNode(c, src)
		}
		if depth == 0 {
			fmt.Print("\n")
		}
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
