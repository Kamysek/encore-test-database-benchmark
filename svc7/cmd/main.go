package main

import (
	"log"

	encore "sdk.encore.dev/v2"

	"encore.app/svc7"
)

func main() {
	srv := svc7.API.Bind(&svc7.Service{})
	if err := encore.Run(srv); err != nil {
		log.Fatal(err)
	}
}
