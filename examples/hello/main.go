// Command hello is an example app: two pages, one with data and a counter.
package main

import (
	"flag"
	"log"
	"net/http"
	"time"

	site "example.com/hello/gotsx_site"
)

func main() {
	addr := flag.String("addr", "localhost:8080", "address to listen on")
	flag.Parse()
	log.Printf("listening on http://%s", *addr)
	s := &http.Server{Addr: *addr, Handler: site.Handler(), ReadHeaderTimeout: 10 * time.Second}
	log.Fatal(s.ListenAndServe())
}
