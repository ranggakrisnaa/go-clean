package rabbitmq

import (
	"context"
	"fmt"
	"sync"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/sirupsen/logrus"
)

type ConsumerHandler func(msg *amqp.Delivery) error

type ConsumerGroupHandler struct {
	QueueName string
	WorkerNum int
	Handler   ConsumerHandler
	Log       *logrus.Logger

	consumerTags []string
	mu           sync.Mutex
}

func (h *ConsumerGroupHandler) Setup(ch *amqp.Channel) (amqp.Queue, error) {
	args := amqp.Table{
		"x-message-ttl":          int32(60000),
		"x-max-length":           int32(1000),
		"x-dead-letter-exchange": "dlx",
	}
	return ch.QueueDeclare(
		h.QueueName,
		true,
		false,
		false,
		false,
		args,
	)
}

func (h *ConsumerGroupHandler) Cleanup(ch *amqp.Channel) {
	h.mu.Lock()
	defer h.mu.Unlock()

	for _, tag := range h.consumerTags {
		if err := ch.Cancel(tag, false); err != nil {
			h.Log.WithError(err).Errorf("Failed to cancel consumer tag %s", tag)
		} else {
			h.Log.Infof("Cancelled consumer tag %s", tag)
		}
	}
	h.consumerTags = nil
}

func (h *ConsumerGroupHandler) ConsumeQueue(ctx context.Context, conn *amqp.Connection) error {
	for i := 0; i < h.WorkerNum; i++ {
		go func(workerId int) {
			workerCh, err := conn.Channel()
			if err != nil {
				h.Log.WithError(err).Fatalf("Worker %d: failed to open channel", workerId)
			}
			defer func(workerCh *amqp.Channel) {
				err := workerCh.Close()
				if err != nil {
					h.Log.WithError(err).Fatalf("Worker %d: failed to close channel", workerId)
				}
			}(workerCh)

			if _, err := h.Setup(workerCh); err != nil {
				h.Log.WithError(err).Fatalf("Worker %d: failed to declare queue", workerId)
			}

			consumerTag := fmt.Sprintf("%s-worker-%d", h.QueueName, workerId)
			h.mu.Lock()
			h.consumerTags = append(h.consumerTags, consumerTag)
			h.mu.Unlock()

			msgs, err := workerCh.Consume(
				h.QueueName,
				consumerTag,
				false, // auto-ack = false
				false,
				false,
				false,
				nil,
			)
			if err != nil {
				h.Log.WithError(err).Fatalf("Worker %d: failed to start consumer", workerId)
			}

			h.Log.Infof("Worker %d: started consuming with tag %s", workerId, consumerTag)

			for {
				select {
				case <-ctx.Done():
					h.Log.Infof("Worker %d: context canceled, stopping consumer", workerId)
					return
				case msg, ok := <-msgs:
					if !ok {
						h.Log.Infof("Worker %d: message channel closed", workerId)
						return
					}

					if err := h.Handler(&msg); err != nil {
						if nackErr := msg.Nack(false, true); nackErr != nil {
							h.Log.WithError(nackErr).Error("Failed to nack message")
						}
						continue
					}

					if ackErr := msg.Ack(false); ackErr != nil {
						h.Log.WithError(ackErr).Error("Failed to ack message")
					}
				}
			}
		}(i)
	}

	return nil
}
