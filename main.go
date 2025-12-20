package main

import (
	"flag"
	"log"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/mstcl/labrat/config"
	"github.com/mstcl/labrat/internal/beszel"
	"github.com/mstcl/labrat/internal/handler"
)

var addr = flag.String("addr", "0.0.0.0:7070", "address to listen on")

func main() {
	flag.Parse()
	if err := config.Parse(); err != nil {
		log.Fatal("config error:", err)
	}

	beszelInitialConn := beszel.BeszelInitialAuthConnection{
		Host:     config.BeszelHost,
		User:     config.BeszelUser,
		Password: config.BeszelPassword,
	}

	res, err := beszelInitialConn.GetToken()
	if err != nil {
		log.Fatal("beszel initial auth:", err)
	}

	beszel.BeszelToken = res.Token

	go func(res *beszel.BeszelConnection) {
		res.StartBeszelAuthRefreshRoutine()
	}(res)

	r := echo.New()
	r.Use(middleware.Logger())
	r.Use(middleware.Recover())
	r.Use(middleware.GzipWithConfig(middleware.GzipConfig{
		Level: 5,
	}))

	r.GET("/", handler.Index)
	r.GET("/immich", handler.Immich)
	r.GET("/beszel", handler.Beszel)

	r.IPExtractor = echo.ExtractIPDirect()
	r.Server.ReadHeaderTimeout = 5 * time.Second
	r.Server.ReadTimeout = 5 * time.Second
	r.Server.WriteTimeout = 5 * time.Second
	r.Server.IdleTimeout = 60 * time.Second

	if err := r.Start(*addr); err != http.ErrServerClosed {
		log.Fatal("http error:", err)
	}
}
