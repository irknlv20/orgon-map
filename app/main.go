package main

import (
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	// Подключаемся к БД
	db, err := InitDB()
	if err != nil {
		log.Fatalf("Ошибка подключения к БД: %v", err)
	}
	defer db.Close()

	log.Println("✓ Подключение к БД успешно")

	// Создаем таблицы если их нет
	if err := CreateTables(db); err != nil {
		log.Fatalf("Ошибка создания таблиц: %v", err)
	}

	// Запускаем воркер для опроса нод (каждые 30 секунд)
	worker := NewWorker(db, 30*time.Second)
	go worker.Start()

	// Запускаем API сервер
	api := NewAPI(db)
	server := &http.Server{
		Addr:    ":8080",
		Handler: api.Router(),
	}

	// Graceful shutdown
	go func() {
		log.Println("✓ API сервер запущен на :8080")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Ошибка сервера: %v", err)
		}
	}()

	// Ждем сигнала остановки
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Останавливаем сервис...")
	worker.Stop()
}
