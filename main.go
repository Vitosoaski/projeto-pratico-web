package main

import (
	"flag"
	"io/fs"
	"log"
	"net/http"
	"os"

	"ingressos/internal/api"
)

func main() {
	dev := flag.Bool("dev", false, "lê os arquivos de web/ direto do disco")
	flag.Parse()

	// no modo dev dá pra mexer no HTML/CSS/JS sem recompilar
	var static fs.FS = webFS
	if *dev {
		static = os.DirFS(".")
	}

	srv := api.New(static)

	porta := os.Getenv("PORT")
	if porta == "" {
		porta = "8443"
	}
	addr := ":" + porta

	cert, key := os.Getenv("TLS_CERT"), os.Getenv("TLS_KEY")
	if cert != "" && key != "" {
		log.Printf("servidor em https://localhost%s", addr)
		log.Fatal(http.ListenAndServeTLS(addr, cert, key, srv.Routes()))
	}

	log.Printf("servidor em http://localhost%s", addr)
	log.Fatal(http.ListenAndServe(addr, srv.Routes()))
}
