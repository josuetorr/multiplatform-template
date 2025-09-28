package main

import (
	app "github.com/josuetorr/shop-api/internal"
	"github.com/josuetorr/shop-api/routes"
	"github.com/josuetorr/shop-api/storage"
	"github.com/josuetorr/shop-api/store"
)

func main() {
	db, cancel := store.InitSqlite()
	defer cancel()
	fsStorer := &storage.Filesystem{}
	r := routes.Root(db, fsStorer)
	app := app.NewApp(r)
	stop := app.Run()
	<-stop
	app.Shutdown()
}
