package main

import (
	"context"
	"encoding/json"
	"time"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"github.com/sirupsen/logrus"
	"github.com/wal99d/toll-calculator/aggregator/client"
	"github.com/wal99d/toll-calculator/types"
)

type KafkaConsumer struct {
	consumer    *kafka.Consumer
	isRunning   bool
	calcService CalculatorServicer
	aggClinet   client.Client
}

func NewKafkaConsumer(topic string, svc CalculatorServicer, aggClinet client.Client) (*KafkaConsumer, error) {
	c, err := kafka.NewConsumer(&kafka.ConfigMap{
		"bootstrap.servers": "localhost",
		"group.id":          "myGroup",
		"auto.offset.reset": "earliest",
	})
	if err != nil {
		return nil, err
	}

	c.SubscribeTopics([]string{topic}, nil)

	return &KafkaConsumer{
		consumer:    c,
		calcService: svc,
		aggClinet:   aggClinet,
	}, nil

}

func (c *KafkaConsumer) Start() {
	logrus.Info("Kafka transport started")
	c.isRunning = true
	c.readMessageLoop()
}

func (c *KafkaConsumer) readMessageLoop() {
	for c.isRunning {
		//`timeout` may be set to -1 for
		// indefinite wait.
		msg, err := c.consumer.ReadMessage(-1)
		if err != nil {
			logrus.Errorf("kafka consume error: %s", err)
			continue
		}
		var data types.OBUData
		if err := json.Unmarshal(msg.Value, &data); err != nil {
			logrus.Errorf("JSON error: %s", err)
			logrus.WithFields(logrus.Fields{
				"err":       err,
				"reqeustID": data.RequestID,
			}).Error("readMessageLoop")
			continue
		}
		distance, err := c.calcService.CalculateDistance(data)
		if err != nil {
			logrus.Errorf("calculation error: %s", err)
			continue
		}
		req := &types.AggregateRequest{
			Value: distance,
			ObuID: int32(data.OBUID),
			Unix:  time.Now().UnixNano(),
		}
		if err := c.aggClinet.Aggregate(context.Background(), req); err != nil {
			logrus.Errorf("aggregate error %s", err)
			continue
		}
	}

}

func (c *KafkaConsumer) Close() {
	c.isRunning = false
}
