package rocketmq

import (
	sdk "github.com/aliyunmq/mq-http-go-sdk"
	"github.com/gogap/errors"
	mylog "gitlab.ikbvip.com/iec/mtm/backend/iec-mtm-common/log"
	"strings"
	"time"
)

type Config struct {
	Endpoint   string
	AccessKey  string
	SecretKey  string
	InstanceId string
}

type Client struct {
	client sdk.MQClient
	log    mylog.Log
}

type mq interface {
	Producer(instanceId, topic string, msg sdk.PublishMessageRequest) (sdk.PublishMessageResponse, error)
	Consumer(instanceId, topic, groupId string, tags []string, handleFunc func(sdk.ConsumeMessageEntry) error)
}

func NewRocketMq(config Config, log mylog.Log) *Client {
	// 设置HTTP协议客户端接入点，进入消息队列RocketMQ版控制台实例详情页面的接入点区域查看。
	// AccessKey ID阿里云身份验证，在阿里云RAM控制台创建。
	// AccessKey Secret阿里云身份验证，在阿里云RAM控制台创建。
	// 消息所属的Topic，在消息队列RocketMQ版控制台创建。
	// Topic所属的实例ID，在消息队列RocketMQ版控制台创建。
	// 若实例有命名空间，则实例ID必须传入；若实例无命名空间，则实例ID传入null空值或字符串空值。实例的命名空间可以在消息队列RocketMQ版控制台的实例详情页面查看。
	return &Client{
		client: sdk.NewAliyunMQClient(config.Endpoint, config.AccessKey, config.SecretKey, ""),
		log:    log,
	}
}

func (r *Client) Producer(instanceId, topic string, msg sdk.PublishMessageRequest) (sdk.PublishMessageResponse, error) {
	mqProducer := r.client.GetProducer(instanceId, topic)
	return mqProducer.PublishMessage(msg)
}

func (r *Client) Consumer(instanceId, topic, groupId string, tags []string, handleFunc func(sdk.ConsumeMessageEntry) error) {
	var tag string
	for i := 0; i < len(tags); i++ {
		if i == len(tags)-1 {
			tag += tags[i]
		} else {
			tag += tags[i] + "||"
		}
	}
	mqConsumer := r.client.GetConsumer(instanceId, topic, groupId, tag)
	for {
		endChan := make(chan int)
		respChan := make(chan sdk.ConsumeMessageResponse)
		errChan := make(chan error)
		go func() {
			select {
			case resp := <-respChan:
				{
					// 处理业务逻辑。
					var handles []string
					r.log.With(&mylog.Tags{BizType: "rocketmq consume"}).Info("Consume %d messages---->\n", len(resp.Messages))
					for _, v := range resp.Messages {
						r.log.With(&mylog.Tags{BizType: "rocketmq consume"}).Info("Consume %+v messages---->\n", v)
						err := handleFunc(v)
						if err != nil {
							r.log.With(&mylog.Tags{BizType: "rocketmq consume"}).Error("Consume handleFunc err ---->\n", err)
						}
						handles = append(handles, v.ReceiptHandle)
					}

					// NextConsumeTime前若不确认消息消费成功，则消息会被重复消费。
					// 消息句柄有时间戳，同一条消息每次消费拿到的都不一样。
					ackErr := mqConsumer.AckMessage(handles)
					if ackErr != nil {
						// 某些消息的句柄可能超时，会导致消息消费状态确认不成功。
						r.log.With(&mylog.Tags{BizType: "rocketmq consume"}).Error(ackErr)
						if errAckItems, ok := ackErr.(errors.ErrCode).Context()["Detail"].([]sdk.ErrAckItem); ok {
							for _, errAckItem := range errAckItems {
								r.log.With(&mylog.Tags{BizType: "rocketmq consume"}).Error("\tErrorHandle:%s, ErrorCode:%s, ErrorMsg:%s\n",
									errAckItem.ErrorHandle, errAckItem.ErrorCode, errAckItem.ErrorMsg)
							}
						} else {
							r.log.With(&mylog.Tags{BizType: "rocketmq consume"}).Error("ack err =", ackErr)
						}
						time.Sleep(time.Duration(3) * time.Second)
					} else {
						r.log.With(&mylog.Tags{BizType: "rocketmq consume"}).Info("Ack ---->\n\t%s\n", handles)
					}

					endChan <- 1
				}
			case err := <-errChan:
				{
					// Topic中没有消息可消费。
					if strings.Contains(err.(errors.ErrCode).Error(), "MessageNotExist") {
						//r.log.With(&mylog.Tags{BizType: "rocketmq consume"}).Info("No new message, continue!")
					} else {
						r.log.With(&mylog.Tags{BizType: "rocketmq consume"}).Error(err)
						time.Sleep(time.Duration(3) * time.Second)
					}
					endChan <- 1
				}
			case <-time.After(35 * time.Second):
				{
					r.log.With(&mylog.Tags{BizType: "rocketmq consume"}).Error("Timeout of consumer message ??")
					endChan <- 1
				}
			}
		}()

		// 长轮询消费消息，网络超时时间默认为35s。
		// 长轮询表示如果Topic没有消息，则客户端请求会在服务端挂起3s，3s内如果有消息可以消费则立即返回响应。
		mqConsumer.ConsumeMessage(respChan, errChan,
			3, // 一次最多消费3条（最多可设置为16条）。
			3, // 长轮询时间3s（最多可设置为30s）。
		)
		<-endChan
	}
}
