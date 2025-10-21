package main

import (
	"context"
	api "github.com/BohdanIpy/trRestApiIntro/internal/app"
	routes "github.com/BohdanIpy/trRestApiIntro/internal/http"
	hnd "github.com/BohdanIpy/trRestApiIntro/internal/http/handler"
	"github.com/BohdanIpy/trRestApiIntro/internal/repository"
	"github.com/BohdanIpy/trRestApiIntro/internal/service"
	"log"
	"os"
)

func main() {
	ctx := context.Background()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	repo := repository.NewRepository()
	newService := service.NewService(repo)
	handler := hnd.NewHandler(newService)

	srv := new(api.Server)
	interrupt := make(chan os.Signal, 1)
	if err := srv.Run("8000", routes.InitRoutes(handler)); err != nil {
		log.Fatal(err)
	}
	<-interrupt

}
