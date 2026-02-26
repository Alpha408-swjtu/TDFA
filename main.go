package main

import (
	"TDFA/traffic_handle"
	"log"
)

func main() {

	if err := traffic_handle.StartGrpcServer(); err != nil {
		log.Fatal(err)
	}

	// scale.GetPodNetworkInfo("nginx-5947f4cc44-4nd5r", "nginx", 2)
}
