package main

import (
	"database/sql"
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"

	// Подключаем наши новые папки
	"github.com/makvch/subscription-service/internal/handlers"
	"github.com/makvch/subscription-service/internal/repository"
)

func main() {
	// 1. Настраиваем красивый логгер
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	// 2. Читаем .env файл
	if err := godotenv.Load(); err != nil {
		logger.Warn("Файл .env не найден, используются переменные окружения системы")
	}

	// 3. Формируем строку подключения к БД
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"),
	)

	// 4. Подключаемся к базе
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		logger.Error("Ошибка подключения к БД", "err", err)
		os.Exit(1)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		logger.Error("БД недоступна", "err", err)
		os.Exit(1)
	}
	logger.Info("Успешное подключение к PostgreSQL")

	// 5. Запускаем миграции
	runMigrations(db, logger)

	// 6. ИНИЦИАЛИЗАЦИЯ НАШИХ СЛОЕВ (Вот тут магия)
	repo := repository.NewSubscriptionRepo(db)
	handler := handlers.NewSubscriptionHandler(repo)

	// 7. Настраиваем роутер
	r := chi.NewRouter()
	r.Get("/ping", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("pong"))
	})

	// Наши CRUDL ручки:
	r.Post("/subscriptions", handler.Create)        // Создать
	r.Get("/subscriptions", handler.GetAll)         // Получить все
	r.Get("/subscriptions/{id}", handler.GetByID)   // Получить одну по ID
	r.Put("/subscriptions/{id}", handler.Update)    // Обновить
	r.Delete("/subscriptions/{id}", handler.Delete) // Удалить

	// Ручка калькулятора (Пункт 2 из ТЗ)
	r.Post("/subscriptions/calculate", handler.CalculateCost)

	// 8. Запускаем сервер
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	logger.Info("Сервер запущен", "port", port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		logger.Error("Ошибка запуска сервера", "err", err)
	}
}

func runMigrations(db *sql.DB, logger *slog.Logger) {
	driver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		logger.Error("Ошибка создания драйвера миграций", "err", err)
		return
	}

	m, err := migrate.NewWithDatabaseInstance("file://migrations", "postgres", driver)
	if err != nil {
		logger.Error("Ошибка инициализации миграций", "err", err)
		return
	}

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		logger.Error("Ошибка применения миграций", "err", err)
	} else {
		logger.Info("Миграции успешно применены")
	}
}
