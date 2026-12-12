package main

import (
	"log"

	encore "sdk.encore.dev/v2"

	"encore.app/svc4"
)

func main() {
	srv := svc4.API.Bind(&svc4.Service{})
	if err := encore.Run(srv); err != nil {
		log.Fatal(err)
	}
}
