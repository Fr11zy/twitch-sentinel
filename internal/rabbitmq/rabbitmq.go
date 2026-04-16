package rabbitmq

import (
	"fmt"
	"context"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Client struct {
	Connection *amqp.Connection
	Channel *amqp.Channel
}

func NewClient(url string) (*Client, error){
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, fmt.Errorf("Ошибка подключения к RabbitMQ: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		return nil, fmt.Errorf("Ошибка открытия канала: %w", err)
	}

	_, err = ch.QueueDeclare(
		"twitch_messages",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("Ошибка объявления очереди: %w", err)
	}

	return &Client{
		Connection: conn,
		Channel:    ch,
	}, nil
}

func (cl *Client) Publish(message []byte) error {
	err := cl.Channel.PublishWithContext(
		context.Background(),
		"",
		"twitch_messages",
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body: message,
		},
	)

	if err != nil {
		return fmt.Errorf("Ошибка отправки в RabbitMQ: %w", err)
	}

	return nil
}

func (cl *Client) Close() {
	if cl.Channel != nil {
		cl.Channel.Close()
	}
	if cl.Connection != nil {
		cl.Connection.Close()
	}
}
