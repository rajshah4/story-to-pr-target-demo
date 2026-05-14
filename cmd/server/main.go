package main

import (
	"flag"
	"log"
	"net/http"

	"github.com/rajshah4/story-to-pr-target-demo/internal/app"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:18081", "HTTP listen address")
	flag.Parse()

	log.Printf("listening on http://%s", *addr)
	if err := http.ListenAndServe(*addr, app.NewHandler(app.DefaultResolver(), app.NewAuditRecorder())); err != nil {
		log.Fatal(err)
	}
}
