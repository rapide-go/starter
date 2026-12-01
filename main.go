package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"text/tabwriter"

	"github.com/rapide-go/rapide/config"
	"github.com/rapide-go/rapide/http/typegen"
	"starter/bootstrap"
	appcfg "starter/config"
)

func main() {
	cfg, err := config.Load[appcfg.AppConfig](config.WithEnvFile(".env"))
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	srv, r, err := bootstrap.NewApp(context.Background(), cfg)
	if err != nil {
		log.Fatalf("boot: %v", err)
	}

	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "routes":
			w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
			fmt.Fprintln(w, "METHOD\tPATH\tNAME")
			for _, rt := range r.Routes() {
				fmt.Fprintf(w, "%s\t%s\t%s\n", rt.Method, rt.Path, rt.Name)
			}
			_ = w.Flush()
			return
		case "typegen":
			if err := typegen.Generate(r, "resources/js/rapide"); err != nil {
				log.Fatalf("typegen: %v", err)
			}
			fmt.Println("Generated TypeScript routes and types in resources/js/rapide")
			return
		}
	}

	if err := srv.RunUntilSignal(); err != nil {
		log.Fatalf("serve: %v", err)
	}
}
