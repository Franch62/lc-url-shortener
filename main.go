package main

import (
	"br.com.franch62.urlshortener/api"
	"br.com.franch62.urlshortener/domain"
	"br.com.franch62.urlshortener/infrastructure"
	"github.com/labstack/echo"
)

func main() {
	e := echo.New()
	v1g := e.Group("/v1")

	pool := infrastructure.NewPool()
	db := infrastructure.NewDB(pool)
	defer db.Close()

	shortner := domain.NewBase62Shortener(db)
	h := api.NewUrlHandler(shortner)
	h.Register(v1g)
	e.Logger.Fatal(e.Start(":8080"))
}
