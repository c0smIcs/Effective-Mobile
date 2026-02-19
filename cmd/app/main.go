package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/c0smIcs/Effective-Mobile/internal/handler"
	"github.com/c0smIcs/Effective-Mobile/internal/repository"
	"github.com/c0smIcs/Effective-Mobile/pkg/logger"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/spf13/viper"
	_ "github.com/c0smIcs/Effective-Mobile/docs"
	httpSwagger "github.com/swaggo/http-swagger"
)

func initConfig() error {
	viper.AddConfigPath("internal/configs")
	viper.SetConfigName("config")

	return viper.ReadInConfig()
}

// @title Subscription API
// @version 1.0
// @description Сервис для управления подписками
// @host localhost:8080
// @BasePath /
func main() {
	logger.InitLogger()

	if err := initConfig(); err != nil {
		slog.Error("error initializing configs", "err", err.Error())
	}
	viper.AutomaticEnv()

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
		viper.GetString("db.user"),
		viper.GetString("db.password"),
		viper.GetString("db.host"),
		viper.GetString("db.port"),
		viper.GetString("db.name"),
		viper.GetString("db.sslmode"),
	)
	conn, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		logger.LoggerDBError(err, dsn)
		os.Exit(1)
	}

	logger.LoggerDBConnect(dsn)
	defer conn.Close()

	repo := repository.NewSubscriptionRepo(conn)

	subHandler := &handler.SubscriptionHandler{
		Repo: repo,
	}

	http.HandleFunc("POST /subscriptions", subHandler.Create)
	http.HandleFunc("GET /subscriptions/{id}", subHandler.Read)
	http.HandleFunc("PUT /subscriptions/{id}", subHandler.Update)
	http.HandleFunc("DELETE /subscriptions/{id}", subHandler.Delete)
	http.HandleFunc("GET /subscriptions", subHandler.List)
	http.HandleFunc("GET /subscriptions/stats", subHandler.Stats)
	http.HandleFunc("GET /swagger/", httpSwagger.WrapHandler)

	slog.Info("Сервер запущен", slog.String("port", "8080"))
	if err := http.ListenAndServe(":8080", nil); err != nil {
		slog.Error("Ошибка запуска сервера", "err", err)
	}
}
