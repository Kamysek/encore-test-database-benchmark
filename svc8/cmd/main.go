package main

import (
	"log"

	encore "sdk.encore.dev/v2"

	"encore.app/svc8"
)

func main() {
	srv := svc8.API.Bind(&svc8.Service{})
	if err := encore.Run(srv); err != nil {
		log.Fatal(err)
	}
}
