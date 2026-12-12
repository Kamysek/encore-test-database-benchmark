package main

import (
	"log"

	encore "sdk.encore.dev/v2"

	"encore.app/svc6"
)

func main() {
	srv := svc6.API.Bind(&svc6.Service{})
	if err := encore.Run(srv); err != nil {
		log.Fatal(err)
	}
}
