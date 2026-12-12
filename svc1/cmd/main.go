package main

import (
	"log"

	encore "sdk.encore.dev/v2"

	"encore.app/svc1"
)

func main() {
	srv := svc1.API.Bind(&svc1.Service{})
	if err := encore.Run(srv); err != nil {
		log.Fatal(err)
	}
}
