package main

import (
	"context"
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/sirupsen/logrus"
	"github.com/wal99d/toll-calculator/aggregator/client"
)

type apiFunc func(http.ResponseWriter, *http.Request) error
type InvoiceHandler struct {
	client client.Client
}

func main() {
	listenAddr := flag.String("port", ":6000", "HTTP Gateway port to listen to")
	aggregateServiceAddr := flag.String("aggServiceAddr", "http://localhost:3000", "the listen address of the aggregator service")
	flag.Parse()
	client := client.NewClient(*aggregateServiceAddr)
	h := &InvoiceHandler{
		client: client,
	}
	http.HandleFunc("/invoice", makeAPIFunc(h.handleGetInvoice))
	logrus.Infof("gateway HTTP gateway is running on port %s", *listenAddr)
	log.Fatal(http.ListenAndServe(*listenAddr, nil))
}

func (h *InvoiceHandler) handleGetInvoice(w http.ResponseWriter, r *http.Request) error {
	logrus.Info("hitting the get invoice inside the gateway")
	idString := r.URL.Query().Get("obu")
	id, _ := strconv.Atoi(idString)
	logrus.Info(id)
	invoice, err := h.client.GetInvoice(context.Background(), id)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, invoice)

}

func writeJSON(w http.ResponseWriter, code int, v any) error {
	w.Header().Add("content-type", "application/json")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		return err
	}
	return nil
}

func makeAPIFunc(fn apiFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		defer func(start time.Time) {
			logrus.WithFields(logrus.Fields{
				"took": time.Since(start),
				"uri":  r.RequestURI,
			}).Info("REQ ::")
		}(time.Now())
		if err := fn(w, r); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"err": err.Error()})
		}
	}
}
