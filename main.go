package main

import (
	"flag"
	"fmt"
	"net/http"
)


func main() {
	name := flag.String("username", "dogan03", "github username to check recent activities.")
	flag.Parse()

	url := fmt.Sprintf("https://api.github.com/users/%s/events", *name)

	resp, err := http.Get(url)
	if err != nil {
			panic(err)
	}
	p := Parser{}

	p.GetInfo(resp)

}