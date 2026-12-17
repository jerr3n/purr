// SPDX-License-Identifier: MPL-2.0
package main

import (
	"fmt"
	"os"

	"github.com/jerr3n/purr/internal/markdown"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: purr <arg>")
		os.Exit(1)
	}
	first := os.Args[1]
	data, _ := os.ReadFile(first)
	markdown.Render(data)
	//res := markdown.Render(data)
	//fmt.Printf(res)
	//data, _ := os.ReadFile("test/kitty.png")
	//os.Stdout.WriteString(kitty.Image(data))
	//os.Stdout.WriteString("\n")
	//os.Stdout.WriteString(kitty.Sized("testing", 3))
	//os.Stdout.WriteString(kitty.Bold(kitty.Sized("testing", 3)))
}
