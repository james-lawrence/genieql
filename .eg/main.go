package main

import (
	"context"
	"log"

	"github.com/egdaemon/eg/runtime/wasi/eg"
	"github.com/egdaemon/eg/runtime/wasi/egenv"
	"github.com/egdaemon/eg/runtime/wasi/eggit"
	"github.com/egdaemon/eg/runtime/wasi/shell"
	"github.com/egdaemon/eg/runtime/x/wasi/eggolang"
	"github.com/egdaemon/eg/runtime/x/wasi/egpostgresql"
)

func Setup(ctx context.Context, id eg.Op) error {
	runtime := eggolang.Runtime().Debug()

	return shell.Run(
		ctx,
		runtime.New("go install -tags genieql.duckdb ./...").Environ("GOBIN", egenv.EphemeralDirectory()),
		runtime.Newf("cp %s /usr/local/bin", egenv.EphemeralDirectory("genieql")).Privileged(),
	)
}

func Generate(ctx context.Context, id eg.Op) error {
	runtime := eggolang.Runtime().EnvironFrom(egpostgresql.Environ()...).Environ("CACHE_DIRECTORY", egenv.CacheDirectory())

	log.Println("postgresql", egpostgresql.AutoLocatePort(ctx))
	return shell.Run(
		ctx,
		runtime.New("go generate ./..."),
		runtime.New("go fmt ./..."),
	)
}

func main() {
	ctx, done := context.WithTimeout(context.Background(), egenv.TTL())
	defer done()

	err := eg.Perform(
		ctx,
		eggit.AutoClone,
		egpostgresql.Auto,
		Setup,
		Generate,
		eggolang.New().Tags("genieql.duckdb").AutoCompile(),
		eggolang.New().Tags("genieql.duckdb").Verbose(true).AutoTest(),
	)

	if err != nil {
		log.Fatalln(err)
	}
}
