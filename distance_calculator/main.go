package main

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/wal99d/toll-calculator/aggregator/client"
)

const (
	kafkaTopic = "obudata"
	// aggregatorEndpoint     = "http://localhost:3000/aggregator"
	// aggregatorGRPCEndpoint = "localhost:3001"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal(err)
	}
	var (
		httpListenAddr = os.Getenv("AGG_HTTP_ENDPOINT")
		grpcListenAddr = os.Getenv("AGG_GRPC_ENDPOINT")
	)
	svc := NewLoggingMiddleware(NewCalculatorService())
	grpcclient, err := client.NewGRPCClient(fmt.Sprintf("localhost%s", grpcListenAddr))
	if err != nil {
		log.Fatal(err)
	}
	httpClient := client.NewClient(fmt.Sprintf("http://localhost%s/aggregator", httpListenAddr))
	_ = grpcclient
	c, err := NewKafkaConsumer(kafkaTopic, svc, httpClient)
	if err != nil {
		log.Fatal(err)
	}
	c.Start()
}
