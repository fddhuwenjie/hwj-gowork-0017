package main

import (
	"log"
	"net/http"

	"labfreezer/internal/clock"
	"labfreezer/internal/httpapi"
	"labfreezer/internal/service"
	"labfreezer/internal/storage"
)

func main() {
	st := storage.NewMemoryStore(clock.RealClock{})
	if err := st.SeedDefault(); err != nil {
		log.Fatal(err)
	}
	svc := service.NewLabService(st)
	h := httpapi.NewHandler(svc)
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)
	log.Println("实验室冻存架位调拨服务监听 :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
