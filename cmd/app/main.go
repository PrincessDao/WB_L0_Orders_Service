package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	configuration "wb-l0-orders-service/configuration"
	"wb-l0-orders-service/httpserver"
	"wb-l0-orders-service/nats"
	"wb-l0-orders-service/repository"
	usecase "wb-l0-orders-service/usecase"
)

func main() {
	config := configuration.Load()
	
	sigChannel := make(chan os.Signal, 1)
	signal.Notify(sigChannel, syscall.SIGINT, syscall.SIGTERM)

	dbConn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		config.Database.Host, config.Database.Port, config.Database.User, config.Database.Password, config.Database.DBName, config.Database.SSLMode)
	
	dbRepo, err := repository.NewPostgresRepository(dbConn)
	if err != nil {
		log.Println("Подключение к БД с параметрами:", dbConn)
		log.Fatalf("Ошибка подключения к базе данных: %v", err)
	}

	service := usecase.NewOrderService(dbRepo)

	if initErr := dbRepo.InitDB(); initErr != nil {
		log.Printf("Предупреждение: не удалось инициализировать таблицы БД: %v", initErr)
	} else {
		log.Println("Таблицы базы данных успешно инициализированы")
	}

	log.Printf("Сервис запущен с %d заказами в кэше", service.GetCacheSize())

	httpRouter := httpserver.NewRouter(service)

	httpServer := &http.Server{
		Addr:    ":" + config.HTTP.Port,
		Handler: httpRouter,
	}

	go startHTTPServer(httpServer, config.HTTP.Port)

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
	log.Printf("Проверка health: http://localhost:%s/health", config.HTTP.Port)
	log.Printf("Получить заказ: http://localhost:%s/order/{id}", config.HTTP.Port)

	<-sigChannel
	
	log.Println("Завершение работы сервиса...")
	sub.Unsubscribe()
	natsSub.Close()
	dbRepo.Close()
}

func startHTTPServer(server *http.Server, port string) {
	log.Printf("Запуск HTTP сервера на порту %s", port)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Ошибка HTTP сервера: %v", err)
	}
}