package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"cs-config-parser/internal/config"
	"cs-config-parser/internal/logger"
	"cs-config-parser/internal/parser"
	"cs-config-parser/internal/strapi"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("Ошибка загрузки конфигурации: %v\n", err)
		os.Exit(1)
	}

	log := logger.New(&cfg.Logging)
	log.Info("Запуск парсера сайта")

	strapiClient := strapi.New(&cfg.Strapi, log)

	parser := parser.New(cfg, log, strapiClient)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		log.Info("Получен сигнал завершения, останавливаем парсер...")
		cancel()
	}()

	go func() {
		categories, err := strapiClient.GetCategories()
		if err != nil {
			panic(err)
		}

		for _, category := range categories {
			log.Infof("Запустили парсинг категории %s", category.Name)
			if err := parser.ParseConigs(category.Name); err != nil {
				log.Errorf("Ошибка парсинг категории: %v", err)
			}
			log.Info("Спарсили всю категорию")
		}
	}()

	<-ctx.Done()
	log.Info("Парсер остановлен")
}
