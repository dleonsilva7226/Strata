package main

import (
	"log"
	"net"
	"os"
	"strings"

	"github.com/container-storage-interface/spec/lib/go/csi"
	"github.com/dleonsilva7226/Strata.git/pkg/driver"
	"google.golang.org/grpc"

)

const (
	CSI_ENDPOINT = "CSI_ENDPOINT"
)

func main() {
	// read raw value from the environment
	csiEndpoint := os.Getenv(CSI_ENDPOINT)

	// strip "unix://" to just get the file path
	socketPath := strings.TrimPrefix(csiEndpoint, "unix://")

	// delete any leftover socket file from a previous run
	os.Remove(socketPath)

	// create and bind the socket, start listening on it
	listener, err := net.Listen("unix", socketPath)

	if err != nil { 
		log.Fatalf("failed to listen: %v", err)
	}

	var opts []grpc.ServerOption

	grpcServer := grpc.NewServer(opts...)

	// allow for the identity 
	csi.RegisterIdentityServer(grpcServer, &driver.IdentityServer{
		DriverName: "strata",
		Version:    "0.1.0",
	})
	grpcServer.Serve(listener)
	
}