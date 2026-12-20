// Command venue is an example Jig site for an event venue.
package main

import (
	"embed"
	"log"

	"github.com/ikozor/jig"

	"example.com/venue/app"
)

//go:embed jig.yaml
var files embed.FS

func main() {
	site := jig.New(files)
	app.Register(site)
	log.Fatal(site.Run())
}
