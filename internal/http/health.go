package http

import (
	"math/rand/v2"
	"net/http"
	"time"
)

func Health(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
}

func Ready(w http.ResponseWriter, _ *http.Request) {
	// типа проверили что всё нужное работает
	time.Sleep(time.Duration(rand.IntN(200)) * time.Millisecond)
	w.WriteHeader(http.StatusOK)
}
