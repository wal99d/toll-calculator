package main

import (
	"fmt"

	"github.com/sirupsen/logrus"
	"github.com/wal99d/toll-calculator/types"
)

const basePrice = 3.15

type MiddlewareFunc func(Aggregator) Aggregator

type Aggregator interface {
	AggregateDistance(types.Distance) error
	CalculateInvoice(int) (*types.Invoice, error)
}

type Storer interface {
	Insert(types.Distance) error
	Get(int) (float64, error)
}

type InvoiceAggregator struct {
	store Storer
}

func NewInvoiceAggregator(store Storer, md ...MiddlewareFunc) *InvoiceAggregator {
	invoiceAggregator := &InvoiceAggregator{
		store: store,
	}
	for _, m := range md {
		m(invoiceAggregator)
	}
	return invoiceAggregator
}

func (i *InvoiceAggregator) AggregateDistance(dist types.Distance) error {
	logrus.WithFields(logrus.Fields{
		"obuid": dist.OBUID,
		"value": dist.Value,
		"unix":  dist.Unix,
	}).Info("Aggregating Distnace")
	return i.store.Insert(dist)
}

func (i *InvoiceAggregator) CalculateInvoice(obuid int) (*types.Invoice, error) {
	dist, err := i.store.Get(obuid)
	if err != nil {
		return nil, fmt.Errorf("obu id %d not found", obuid)
	}
	inv := &types.Invoice{
		OBUID:         obuid,
		TotalDistance: dist,
		TotalAmount:   basePrice * dist,
	}
	return inv, nil
}
