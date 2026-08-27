// main.go
package main

import (
	"log"
	"net/http"
	"os"
	"strconv"

	"noduspad-pc/internal/applister"
	"noduspad-pc/internal/config"
	"noduspad-pc/internal/exec"
	"noduspad-pc/internal/store"
	"noduspad-pc/internal/ws"
)

func main() {
	cfg, err := config.Load(os.Args[1:], os.Getenv)
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	st := store.New(cfg.CommandsPath)
	ex := exec.New()
	apps := applister.New()

	srv := ws.NewServer(cfg.Password, st, apps, ex)

	addr := ":" + strconv.Itoa(cfg.Port)
	log.Printf("noduspad-pc listening on %s (commands: %s)", addr, cfg.CommandsPath)
	if err := http.ListenAndServe(addr, srv); err != nil {
		log.Fatal(err)
	}
}
