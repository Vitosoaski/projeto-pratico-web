package main

import (
	"context"
	"flag"
	"io/fs"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"

	"ingressos/internal/api"
	"ingressos/internal/store"
)

func main() {
	dev := flag.Bool("dev", false, "lê os arquivos de web/ direto do disco")
	flag.Parse()

	// carrega o .env se existir; variáveis já definidas no sistema têm prioridade
	_ = godotenv.Load()

	// no modo dev dá pra mexer no HTML/CSS/JS sem recompilar
	var static fs.FS = webFS
	if *dev {
		static = os.DirFS(".")
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL não definida (veja o .env.example)")
	}
	st, err := store.Open(context.Background(), dbURL)
	if err != nil {
		log.Fatal(err)
	}
	defer st.Close()

	srv := api.New(st, static)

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
