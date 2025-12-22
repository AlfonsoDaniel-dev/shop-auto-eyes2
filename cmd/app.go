package main

import (
	"log"
	"shop-auto-eyes/cmd/config"

	"github.com/jackc/pgx/v5/pgxpool"
)

type App struct {
	Host string
	Port string
	Db   *pgxpool.Pool
}

func NewApp() (*App, error) {

	err := config.LoadConfig()
	if err != nil {
		log.Fatal(err)
	}

	return &App{}, err
}
