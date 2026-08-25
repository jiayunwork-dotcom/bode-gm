package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"bode-gm/internal/api"
	"bode-gm/internal/margin"
	"bode-gm/internal/params"
	"bode-gm/internal/tf"
)

func main() {
	if len(os.Args) < 2 {
		usage(os.Stderr)
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "margins":
		err = runMargins(os.Args[2:])
	case "serve":
		err = runServe(os.Args[2:])
	case "help", "-h", "--help":
		usage(os.Stdout)
		return
	default:
		fmt.Fprintf(os.Stderr, "bode-gm: unknown subcommand %q\n\n", os.Args[1])
		usage(os.Stderr)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "bode-gm:", err)
		os.Exit(1)
	}
}

func usage(w *os.File) {
	fmt.Fprintln(w, `usage: bode-gm <subcommand> [flags]

subcommands:
  margins -config file.json    compute gain/phase margins from a request file
  serve [-addr :8080]          start web UI and API server`)
}

func runMargins(args []string) error {
	fs := flag.NewFlagSet("margins", flag.ContinueOnError)
	config := fs.String("config", "", "path to JSON request file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *config == "" {
		return fmt.Errorf("margins needs -config")
	}
	b, err := os.ReadFile(*config)
	if err != nil {
		return err
	}
	var req params.Request
	if err := json.Unmarshal(b, &req); err != nil {
		return err
	}
	t, err := req.ToTF()
	if err != nil {
		return err
	}
	m, err := margin.Compute(t, 1e-4, 1e4, 4000)
	if err != nil {
		return err
	}
	fmt.Printf("gain_crossover=%.6g has=%v\n", m.GainCrossover, m.HasGainCrossover)
	fmt.Printf("phase_crossover=%.6g has=%v\n", m.PhaseCrossover, m.HasPhaseCrossover)
	fmt.Printf("phase_margin=%.4f deg\n", m.PhaseMargin)
	fmt.Printf("gain_margin=%.4g (%.4f dB)\n", m.GainMargin, m.GainMarginDB)
	fmt.Printf("stable=%v\n", m.Stable)
	return nil
}

func runServe(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	addr := fs.String("addr", ":8080", "listen address")
	webDir := fs.String("web", "web", "path to web static files")
	if err := fs.Parse(args); err != nil {
		return err
	}
	cfg := api.Config{Addr: *addr, WebDir: *webDir}
	srv := api.New(cfg)
	fmt.Fprintf(os.Stderr, "bode-gm: listening on %s\n", *addr)
	return srv.ListenAndServe()
}

var _ = tf.FromCoeffs
