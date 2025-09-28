package main

import (
	app "github.com/josuetorr/space/api/internal"
	"github.com/josuetorr/space/api/routes"
	"github.com/josuetorr/space/api/storage"
	"github.com/josuetorr/space/api/store"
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
