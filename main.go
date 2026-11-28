// Command xr-gov-app formats labels with strkit.
package main

import (
	"fmt"

	"go.xrtest.dev/strkit"
)

func run(label string) string { return strkit.KitWrap(strkit.KitPad(label, 8)) }

func tidy(label string) string { return strkit.KitPad(strkit.KitTrim(label), 4) }

func main() { fmt.Println(run("a"), tidy(" b ")) }
