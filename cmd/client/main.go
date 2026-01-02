package main

import (
	"context"
	"crypto/tls"
	"log"
	"net/http"

	"connectrpc.com/connect"
	"github.com/quic-go/quic-go/http3"

	http3testv1 "github.com/jsazanami-del/connectrpc-over-quic/pkg/gen/http3test/v1"
	"github.com/jsazanami-del/connectrpc-over-quic/pkg/gen/http3test/v1/http3testv1connect"
)

const (
	skipVerify = true
	url        = "https://127.0.0.1:6660"

	// skipVerify = false
	// url        = "https://demo.connectrpc.com"
)

var reqBody = &http3testv1.TestApiRequest{Name: "Hello World!"}

func main() {
	roundTripper := &http3.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: skipVerify,
		},
	}
	defer roundTripper.Close()
	client := &http.Client{
		Transport: roundTripper,
	}

	svcClient := http3testv1connect.NewTestServiceClient(client, url, connect.WithGRPC())

	log.Println("connect: ", url)
	log.Println("send: ", reqBody)
	resp, err := svcClient.TestApi(context.Background(), reqBody)
	if err != nil {
		log.Fatalf("error: %s", err)
	}

	log.Println("recv: ", resp.GetMessage())
}
