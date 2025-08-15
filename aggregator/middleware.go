package main

import (
	"time"

	"github.com/sirupsen/logrus"
	"github.com/wal99d/toll-calculator/types"
)

type LoggingMiddleware struct {
	next Aggregator
}

func NewLoggingMiddleware(next Aggregator) Aggregator {
	return &LoggingMiddleware{
		next: next,
	}
}

func (m *LoggingMiddleware) AggregateDistance(dist types.Distance) (err error) {
	defer func(start time.Time) {
		logrus.WithFields(logrus.Fields{
			"took": time.Since(start),
			"err":  err,
			"func": "AggregateDistance",
		}).Info("AggregateDistance")
	}(time.Now())
	err = m.next.AggregateDistance(dist)
	return
}

func (m *LoggingMiddleware) CalculateInvoice(obuid int) (inv *types.Invoice, err error) {
	var (
		distance float64
		amount   float64
	)
	if inv != nil {
		distance = inv.TotalDistance
		amount = inv.TotalAmount
	}
	defer func(start time.Time) {
		logrus.WithFields(logrus.Fields{
			"took":          time.Since(start),
			"err":           err,
			"obuID":         obuid,
			"totalDistance": distance,
			"totalAmount":   amount,
		}).Info("CalculateInvoice")
	}(time.Now())
	inv, err = m.next.CalculateInvoice(obuid)
	return
}
