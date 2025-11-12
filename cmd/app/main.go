package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/lib/pq"
	configuration "wb-l0-orders-service/configuration"
	"wb-l0-orders-service/cachemem"
	"wb-l0-orders-service/httpserver"
	"wb-l0-orders-service/nats"
	"wb-l0-orders-service/repository"
	"wb-l0-orders-service/usecase"
)

func main() {
	config := configuration.Load()
	sigChannel := make(chan os.Signal, 1)
	signal.Notify(sigChannel, syscall.SIGINT, syscall.SIGTERM)

	dbConnStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		config.Database.Host, config.Database.Port, config.Database.User, config.Database.Password,
		config.Database.DBName, config.Database.SSLMode)

	db, err := sql.Open("postgres", dbConnStr)
	if err != nil {
		log.Fatalf("Ошибка подключения к базе данных: %v", err)
	}
	defer db.Close()

	dbRepo := repository.NewPostgresRepository(db)

	cache := cachemem.New()
	service := usecase.NewOrderService(dbRepo, cache)
	httpRouter := httpserver.NewRouter(service)
	httpServer := &http.Server{
		Addr:    ":" + config.HTTP.Port,
		Handler: httpRouter,
	}

	go func() {
		log.Printf("Запуск HTTP сервера на порту %s", config.HTTP.Port)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Ошибка HTTP сервера: %v", err)
		}
	}()

	natsSub := nats.NewSubscriber(
		config.NATS.ClusterID,
		config.NATS.ClientID,
		config.NATS.URL,
		config.NATS.Subject,
		service,
	)
	if connErr := natsSub.Connect(); connErr != nil {
		log.Fatalf("Ошибка подключения к NATS: %v", connErr)
	}
	sub, subErr := natsSub.Subscribe()
	if subErr != nil {
		log.Fatalf("Ошибка подписки на NATS: %v", subErr)
	}

	log.Println("NATS подписчик успешно запущен")
	log.Println("Сервис работает. Нажмите Ctrl+C для остановки.")
	log.Printf("Веб интерфейс: http://localhost:%s", config.HTTP.Port)

	<-sigChannel
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = sub.Unsubscribe()
	natsSub.Close()
	_ = httpServer.Shutdown(ctx)
	_ = dbRepo.Close()
	log.Println("Сервис остановлен")
}
