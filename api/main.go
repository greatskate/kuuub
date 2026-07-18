package main

import (
	"log"
	"net/http"

	httphandler "kuuub/api/internal/adapters/http"
	kubernetesadapter "kuuub/api/internal/adapters/kubernetes"
	"kuuub/api/internal/application"
)

func main() {
	clientset, err := kubernetesadapter.NewClientset()
	if err != nil {
		log.Fatal(err)
	}

	repo := kubernetesadapter.NewPodRepository(clientset)
	service := application.NewPodService(repo)
	podHandler := httphandler.NewPodHandler(service)

	mux := http.NewServeMux()
	mux.HandleFunc("/pods", httphandler.WithCORS(podHandler.Pods))

	log.Fatal(http.ListenAndServe(":8080", mux))
}
