package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/fr11zy/twitch-sentinel/internal/rabbitmq"

	tw "github.com/gempir/go-twitch-irc/v4"
	"github.com/joho/godotenv"
)

type ChatMessage struct {
	Channel string `json:"channel"`
	User    string `json:"user"`
	Text    string `json:"text"`
}

func main() {
	err := godotenv.Load("/home/fr11zy/twitch-sentinel/.env")
	if err != nil {
		log.Fatal("Критическая ошибка: файл .env не найден ни в текущей папке, ни в корне проекта!")
	}

	botName := os.Getenv("TWITCH_BOT_NAME")
	oauthToken := os.Getenv("TWITCH_OAUTH_TOKEN")
	channel := os.Getenv("TWITCH_CHANNEL")
	rabbitmqUrl := os.Getenv("RABBITMQ_URL")

	client := tw.NewClient(botName, oauthToken)
	rabbitClient, err := rabbitmq.NewClient(rabbitmqUrl)
	if err != nil {
		log.Fatal(err)
	}
	defer rabbitClient.Close()

	client.OnConnect(func() {
		fmt.Println("✅ Успешное соединение с сервером Twitch IRC!")
	})

	client.OnPrivateMessage(func(message tw.PrivateMessage) {
		chatMsg := ChatMessage{
			Channel: message.Channel,
			User:    message.User.Name,
			Text:    message.Message,
		}
		
		msgBytes, err := json.Marshal(chatMsg)
		if err != nil {
			log.Println("Ошибка упаковки JSON:", err)
			return
		}
		
		err = rabbitClient.Publish(msgBytes)
		if err != nil {
			log.Println(err)
		} else {
			fmt.Printf("В очередь ушло: [%s] %s\n", chatMsg.User, chatMsg.Text)
		}
	})

	client.Join(channel)

	fmt.Printf("Подключаемся к каналу %s...\n", channel)
	err = client.Connect()
	if err != nil {
		panic(err)
	}
}
