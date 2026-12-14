package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"
)

const (
	name    = "jq-issued-asset"
	version = "0.1.0"
	schema  = "nebu.token_transfer.v1"
)

//go:embed jq-lib/transfers.jq
var module []byte

const filter = `import "transfers" as transfers; transfers::issued_asset($code; $issuer)`

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, in io.Reader, out, diagnostics io.Writer) int {
	flags := flag.NewFlagSet(name, flag.ContinueOnError)
	flags.SetOutput(diagnostics)
	code := flags.String("code", "", "Issued asset code")
	issuer := flags.String("issuer", "", "Stellar issuer account")
	describe := flags.Bool("describe-json", false, "Print processor metadata and exit")
	showVersion := flags.Bool("version", false, "Print the processor version and exit")
	flags.Usage = func() {
		fmt.Fprintln(diagnostics, "Usage: jq-issued-asset --code CODE --issuer ACCOUNT")
		fmt.Fprintln(diagnostics, "Filter Nebu token-transfer NDJSON from stdin. Requires jq on PATH.")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 {
		flags.Usage()
		return 2
	}
	if *describe {
		record := map[string]any{"type": "object", "required": []string{"_schema"},
			"properties": map[string]any{"_schema": map[string]string{"const": schema}}}
		err := json.NewEncoder(out).Encode(map[string]any{
			"name": name, "type": "transform", "version": version,
			"description": "Select Nebu transfers by asset code and issuer",
			"schema":      map[string]any{"id": schema, "input": record, "output": record},
			"flags": []map[string]any{
				{"name": "code", "type": "string", "required": true, "description": "Issued asset code"},
				{"name": "issuer", "type": "string", "required": true, "description": "Stellar issuer account"},
			},
		})
		if err != nil {
			fmt.Fprintln(diagnostics, err)
			return 1
		}
		return 0
	}
	if *showVersion {
		fmt.Fprintln(out, name, version)
		return 0
	}
	if *code == "" || *issuer == "" {
		fmt.Fprintln(diagnostics, "jq-issued-asset: --code and --issuer are required")
		return 2
	}
	jq, err := exec.LookPath("jq")
	if err != nil {
		fmt.Fprintln(diagnostics, "jq-issued-asset: install jq and put it on PATH")
		return 1
	}
	dir, err := os.MkdirTemp("", name+"-")
	if err != nil {
		fmt.Fprintln(diagnostics, err)
		return 1
	}
	defer os.RemoveAll(dir)
	if err := os.WriteFile(filepath.Join(dir, "transfers.jq"), module, 0600); err != nil {
		fmt.Fprintln(diagnostics, err)
		return 1
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	cmd := exec.CommandContext(ctx, jq, "-c", "-L", dir, "--arg", "code", *code, "--arg", "issuer", *issuer, filter)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = in, out, diagnostics
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return 130
		}
		var exited *exec.ExitError
		if errors.As(err, &exited) && exited.ExitCode() > 0 {
			return exited.ExitCode()
		}
		fmt.Fprintln(diagnostics, err)
		return 1
	}
	return 0
}
