package main

import (
	"fmt"
	"log"
	"net/http"
)

type receiver struct{}

func (r *receiver) receivename(name string) string {

	return "Lets learn about Dependency Injection " + name + "!!"
}

func (rec *receiver) Home(w http.ResponseWriter, r *http.Request) {

	name := r.URL.Query().Get("name")

	response := rec.receivename(name)

	fmt.Fprintln(w, response)
}

func main() {
	mux := http.NewServeMux()

	receiverinstance := &receiver{}
	mux.HandleFunc("/", receiverinstance.Home)

	err := http.ListenAndServe(":4000", mux)
	log.Fatal(err)
}
