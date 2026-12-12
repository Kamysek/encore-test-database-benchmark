package main

import (
	"log"

	encore "sdk.encore.dev/v2"

	"encore.app/svc2"
)

func main() {
	srv := svc2.API.Bind(&svc2.Service{})
	if err := encore.Run(srv); err != nil {
		log.Fatal(err)
	}
}
