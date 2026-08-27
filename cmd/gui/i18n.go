// cmd/gui/i18n.go
package main

import (
	"os"
	"strings"
)

type strings_ struct {
	Title         string
	Port          string
	Password      string
	Start         string
	Stop          string
	StatusIdle    string
	StatusRunning string
	StatusError   string
	Events        string
}

var stringsEN = strings_{
	Title:         "noduspad-pc",
	Port:          "Port",
	Password:      "Password",
	Start:         "Start server",
	Stop:          "Stop server",
	StatusIdle:    "Stopped",
	StatusRunning: "Listening on :%d",
	StatusError:   "Error: %s",
	Events:        "Recent events",
}

var stringsES = strings_{
	Title:         "noduspad-pc",
	Port:          "Puerto",
	Password:      "Contraseña",
	Start:         "Iniciar servidor",
	Stop:          "Detener servidor",
	StatusIdle:    "Detenido",
	StatusRunning: "Escuchando en :%d",
	StatusError:   "Error: %s",
	Events:        "Eventos recientes",
}

func pickStrings() strings_ {
	lang := os.Getenv("LANG")
	if strings.HasPrefix(strings.ToLower(lang), "es") {
		return stringsES
	}
	return stringsEN
}
