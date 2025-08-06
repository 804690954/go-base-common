package kafka

import (
	"context"
	"crypto/tls"
	"fmt"
	"github.com/segmentio/kafka-go"
	"github.com/segmentio/kafka-go/sasl/plain"
	mylog "gitlab.ikbvip.com/iec/mtm/backend/iec-mtm-common/log"
	"strings"
	"time"
)

type Config struct {
	Sasl     bool
	Username string
	Password string
	Brokers  string
	Timeout  int64
	MinBytes int
	MaxBytes int
	Topics   []string
	GroupId  string
}

type Client struct {
	reader *kafka.Reader
	log    mylog.Log
	writer *kafka.Writer
}

type mq interface {
	Consumer(offset int64, handleMsg func(msg kafka.Message))
}

func NewKafkaMq(config Config, log mylog.Log) *Client {
	kafkaDialer := &kafka.Dialer{
		Timeout:   time.Duration(config.Timeout) * time.Second,
		DualStack: true,
	}
	if config.Sasl {
		kafkaDialer.SASLMechanism = &plain.Mechanism{
			Username: config.Username,
			Password: config.Password,
		}
		kafkaDialer.TLS = &tls.Config{InsecureSkipVerify: true}
	}
	return &Client{
		reader: kafka.NewReader(kafka.ReaderConfig{
			Brokers:     strings.Split(config.Brokers, ","),
			Dialer:      kafkaDialer,
			MinBytes:    config.MinBytes,
			MaxBytes:    config.MaxBytes,
			GroupTopics: config.Topics,
			GroupID:     config.GroupId}),
		log: log,
	}
}

func (r *Client) Consumer(offset int64, handleFunc func(msg kafka.Message)) {
	defer r.reader.Close()
	r.reader.SetOffset(offset)
	for {
		m, err := r.reader.ReadMessage(context.Background())
		if err != nil {
			r.log.With(&mylog.Tags{BizType: "kafka consume"}).Error(err)
			continue
		}
		//处理msg
		r.log.With(&mylog.Tags{BizType: "kafka consume"}).Info(fmt.Sprintf("kafka read msg partition:%v,val:%q", m.Partition, string(m.Value)))
		handleFunc(m)
	}
}

func (r *Client) Produce(topic string, key string, content string) {
	defer r.writer.Close()
	messages := []kafka.Message{
		{Topic: topic, Key: []byte(key), Value: []byte(content)},
	}
	// 发送消息到Kafka
	err := r.writer.WriteMessages(context.Background(), messages...)
	if err != nil {
		r.log.With(&mylog.Tags{BizType: "kafka produce"}).Error(err)
	}
}
