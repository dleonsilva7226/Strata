package main

import (
	"context"
	"fmt"
	"log"

	csi "github.com/container-storage-interface/spec/lib/go/csi"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	conn, err := grpc.NewClient(
		"unix:///tmp/strata.sock",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatalf("failed to connect: %v", err)
	}
	defer conn.Close()

	client := csi.NewIdentityClient(conn)

	resp, err := client.GetPluginInfo(context.Background(), &csi.GetPluginInfoRequest{})
	if err != nil {
		log.Fatalf("GetPluginInfo failed: %v", err)
	}

	fmt.Printf("Name: %s\nVersion: %s\n", resp.Name, resp.VendorVersion)
}