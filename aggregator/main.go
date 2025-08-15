package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/wal99d/toll-calculator/aggregator/client"
	"github.com/wal99d/toll-calculator/types"
	"google.golang.org/grpc"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal(err)
	}
	var (
		httpListenAddr = os.Getenv("AGG_HTTP_ENDPOINT")
		grpcListenAddr = os.Getenv("AGG_GRPC_ENDPOINT")
	)
	store := NewMemoryStore()
	svc := NewInvoiceAggregator(store, NewLoggingMiddleware)
	go func() {
		log.Fatal(makeGRPCTransport(grpcListenAddr, svc))
	}()
	time.Sleep(time.Second * 5)
	c, err := client.NewGRPCClient(grpcListenAddr)
	if err != nil {
		log.Fatal(err)
	}
	if err := c.Aggregate(context.Background(), &types.AggregateRequest{
		Value: 55,
		ObuID: 1,
		Unix:  time.Now().UnixNano(),
	}); err != nil {
		log.Fatal(err)
	}
	makeHTTPTransport(*&httpListenAddr, svc)
}

func makeHTTPTransport(addr string, svc Aggregator) {
	aggregateHandler := newHTTPMetricsHandler("aggregate")
	invoiceHandler := newHTTPMetricsHandler("invoice")
	http.HandleFunc("/aggregator", aggregateHandler.instrument(handleAggregate(svc)))
	http.HandleFunc("/invoice", invoiceHandler.instrument(handleGetInvoice(svc)))
	log.Fatal(http.ListenAndServe(addr, nil))
}

func makeGRPCTransport(listenAddr string, svc Aggregator) error {
	fmt.Println("grpc transport running on port ", listenAddr)
	ln, err := net.Listen("tcp", listenAddr)
	if err != nil {
		return err
	}
	defer ln.Close()
	server := grpc.NewServer([]grpc.ServerOption{}...)
	types.RegisterAggregatorServer(server, NewGRPCAggregatorServer(svc))
	return server.Serve(ln)

}

func writeJSON(w http.ResponseWriter, status int, v any) error {
	w.WriteHeader(status)
	w.Header().Add("content-type", "application/json")
	return json.NewEncoder(w).Encode(v)
}
