//go:build ignore

// gen compiles the docs site's pages into pages.md.gz (go generate
// ./internal/docs); TestFresh fails when it wasn't run after a docs change.
package main

import (
	"log"
	"os"

	"github.com/lfdominguez/desk/internal/docs"
)

func main() {
	b, err := docs.Pack(os.DirFS("../../site/src/content/docs"))
	if err == nil {
		err = os.WriteFile("pages.md.gz", b, 0o644)
	}
	if err != nil {
		log.Fatal(err)
	}
}
