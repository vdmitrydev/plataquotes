package main

import (
	"plataquotes/internal/quotes"

	_ "github.com/lib/pq"
)

func main() {
	app := quotes.NewApp()
	app.Run()
}
