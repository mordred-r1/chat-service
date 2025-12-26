package main

import (
	"fmt"
	"log"
	"os"

	"github.com/mordred-r1/chat-service/config"
	"github.com/mordred-r1/chat-service/internal/bootstrap"
)

func main() {

	cfg, err := config.LoadConfig(os.Getenv("configPath"))
	if err != nil {
		panic(fmt.Sprintf("ошибка парсинга конфига, %v", err))
	}

	chatStorage := bootstrap.InitPGStorage(cfg)
	chatProducer := bootstrap.InitChatEventProducer(cfg)
	chatService := bootstrap.InitChatService(chatStorage, cfg, chatProducer)
	chatCommandProcessor := bootstrap.InitChatCommandProcessor(chatService)
	chatCommandConsumer := bootstrap.InitChatCommandConsumer(cfg, chatCommandProcessor)

	log.Println("Server started")
	bootstrap.AppRun(chatCommandConsumer)
}
