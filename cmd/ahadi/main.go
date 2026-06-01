package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"strings"

	"github.com/joho/godotenv"
	"github.com/o-richard/ahadi/internal/domain"
	"github.com/o-richard/ahadi/internal/pipeline"
	"github.com/o-richard/ahadi/internal/server"
)

func main() {
	_ = godotenv.Load()
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "pipeline":
		runPipeline(os.Args[2:])
	case "serve":
		runServe(os.Args[2:])
	default:
		usage()
		os.Exit(2)
	}
}

func runPipeline(args []string) {
	flags := flag.NewFlagSet("pipeline", flag.ExitOnError)
	dataDir := flags.String("data-dir", envDefault("AHADI_DATA_DIR", "data"), "data directory")
	year := flags.Int("year", domain.Year, "WorldPop year")
	countries := flags.String("countries", "KEN,UGA", "comma-separated ISO-3 countries")
	_ = flags.Parse(args)

	opts := pipeline.Options{
		DataDir:   *dataDir,
		Year:      *year,
		Countries: splitCSV(*countries),
	}
	if err := pipeline.Run(context.Background(), opts); err != nil {
		slog.Error("pipeline failed", "error", err)
		os.Exit(1)
	}
	slog.Info("pipeline complete", "data_dir", *dataDir)
}

func runServe(args []string) {
	flags := flag.NewFlagSet("serve", flag.ExitOnError)
	addr := flags.String("addr", envDefault("AHADI_ADDR", ":8080"), "server address")
	dataDir := flags.String("data-dir", envDefault("AHADI_DATA_DIR", "data"), "data directory")
	_ = flags.Parse(args)

	e, _ := server.New(server.Config{DataDir: *dataDir})
	slog.Info("serving Ahadi dashboard", "addr", *addr, "data_dir", *dataDir)
	if err := e.Start(*addr); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

func splitCSV(value string) []string {
	var out []string
	for _, part := range strings.Split(value, ",") {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, strings.ToUpper(part))
		}
	}
	return out
}

func envDefault(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: ahadi <pipeline|serve> [flags]")
	fmt.Fprintln(os.Stderr, "")
	fmt.Fprintln(os.Stderr, "commands:")
	fmt.Fprintln(os.Stderr, "  pipeline  download WorldPop/GADM data and build processed dashboard JSON")
	fmt.Fprintln(os.Stderr, "  serve     run the web dashboard")
}
