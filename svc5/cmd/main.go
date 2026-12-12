package main

import (
	"log"

	encore "sdk.encore.dev/v2"

	"encore.app/svc5"
)

func main() {
	srv := svc5.API.Bind(&svc5.Service{})
	if err := encore.Run(srv); err != nil {
		log.Fatal(err)
	}
}
