package main

import (
	"time"

	"github.com/sirupsen/logrus"
	"github.com/wal99d/toll-calculator/types"
)

type LoggingMiddleware struct {
	next CalculatorServicer
}

func NewLoggingMiddleware(next CalculatorServicer) CalculatorServicer {
	return &LoggingMiddleware{
		next: next,
	}
}

func (m *LoggingMiddleware) CalculateDistance(data types.OBUData) (dist float64, err error) {
	defer func(start time.Time) {
		logrus.WithFields(logrus.Fields{
			"took": time.Since(start),
			"dist": dist,
			"err":  err,
		}).Info("calculate distance")
	}(time.Now())
	dist, err = m.next.CalculateDistance(data)
	return
}
