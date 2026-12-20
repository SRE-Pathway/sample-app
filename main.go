// sample-app: a tiny page that shows which build is running, for which client, in which environment,
// so you can watch a Kargo promotion land.
package main

import (
	"fmt"
	"html"
	"log"
	"net/http"
	"os"
)

// version is set at build time: -ldflags "-X main.version=<tag>".
var version = "unknown"

func newMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, "ok")
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		line := fmt.Sprintf("version=%s client=%s env=%s", version, os.Getenv("CLIENT"), os.Getenv("ENVIRONMENT"))
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, "<!doctype html><title>sample-app</title><h1>sample-app</h1><pre>%s</pre>\n", html.EscapeString(line))
	})
	return mux
}

func main() {
	log.Printf("sample-app %s listening on :8080", version)
	log.Fatal(http.ListenAndServe(":8080", newMux()))
}
