package main

import (
	app "github.com/josuetorr/space/api/internal"
	"github.com/josuetorr/space/api/repo"
	"github.com/josuetorr/space/api/routes"
	"github.com/josuetorr/space/api/services"
	"github.com/josuetorr/space/api/store"
)

func main() {
	db, cancel := store.InitSqlite()
	defer cancel()
	// fsStorer := &storage.Filesystem{}
	bookRepo := repo.NewBookRepo(db)
	booksService := services.NewBooksService(bookRepo)
	r := routes.Root(db, booksService)
	app := app.NewApp(r)
	stop := app.Run()
	<-stop
	app.Shutdown()
}
