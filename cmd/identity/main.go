// Command identity is Pulse's identity service: users, organizations, and who may do what.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/RISHII7/pulse/gen/pulse/identity/v1/identityv1connect"
	"github.com/RISHII7/pulse/internal/identity"
	"github.com/RISHII7/pulse/internal/platform/authn"
	"github.com/RISHII7/pulse/internal/platform/config"
	"github.com/RISHII7/pulse/internal/platform/logs"
	"github.com/RISHII7/pulse/internal/platform/postgres"
	"github.com/RISHII7/pulse/internal/platform/rpc"
	"github.com/RISHII7/pulse/internal/platform/server"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "identity:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load("identity", ":8081", os.Getenv, config.Database, config.JWKS)
	if err != nil {
		return err
	}
	log := logs.New(os.Stdout, cfg.Service, cfg.LogLevel)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := postgres.Open(ctx, cfg.DatabaseURL, cfg.Service)
	if err != nil {
		return err
	}
	defer db.Close()

	srv := server.New(log)
	srv.AddCheck("postgres", db.Ping)
	store := identity.NewPostgresStore(db)
	tokens := authn.NewVerifier(authn.NewRemote(cfg.JWKSURL, log))
	orgs := identity.NewHandler(store)
	srv.Handle(identityv1connect.NewOrganizationServiceHandler(orgs, rpc.HandlerOptions(log, tokens)))
	members := identity.NewMemberHandler(store)
	srv.Handle(identityv1connect.NewMemberServiceHandler(members, rpc.HandlerOptions(log, tokens)))
	return srv.Run(ctx, cfg.HTTPAddr, cfg.ShutdownTimeout)
}
