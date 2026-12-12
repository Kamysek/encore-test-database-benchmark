package main

import (
	"log"

	encore "sdk.encore.dev/v2"

	"encore.app/svc3"
)

func main() {
	srv := svc3.API.Bind(&svc3.Service{})
	if err := encore.Run(srv); err != nil {
		log.Fatal(err)
	}
}
