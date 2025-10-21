package main

import (
	"context"
	"fmt"
	api "github.com/BohdanIpy/trRestApiIntro/internal/app"
	routes "github.com/BohdanIpy/trRestApiIntro/internal/http"
	hnd "github.com/BohdanIpy/trRestApiIntro/internal/http/handler"
	"github.com/BohdanIpy/trRestApiIntro/internal/repository"
	"github.com/BohdanIpy/trRestApiIntro/internal/service"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/spf13/viper"
	"log"
	"os"
)

func main() {
	if err := initConfig(); err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	cfg := repository.Config{
		Host:     viper.GetString("db.host"),
		Port:     viper.GetString("db.port"),
		Username: os.Getenv("DB_USERNAME"),
		Password: os.Getenv("DB_PASSWORD"),
		DBName:   os.Getenv("DB_NAME"),
		SSLMode:  viper.GetString("db.sslmode"),
	}

	db, err := repository.NewPostgresDB(cfg)
	if err != nil {
		log.Fatal(err)
	}

	repo := repository.NewRepository(db)
	newService := service.NewService(repo)
	handler := hnd.NewHandler(newService)

	srv := new(api.Server)
	interrupt := make(chan os.Signal, 1)
	if err := srv.Run(viper.GetString("http_port"), routes.InitRoutes(handler)); err != nil {
		log.Fatal(err)
	}
	<-interrupt
	fmt.Println("Shutting down...")
}

func initConfig() error {
	viper.AddConfigPath("configs")
	viper.SetConfigName("config")
	return viper.ReadInConfig()
}
