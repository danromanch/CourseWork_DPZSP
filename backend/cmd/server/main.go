package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"sportbook/internal/booking"
	"sportbook/internal/config"
	"sportbook/internal/events"
	"sportbook/internal/httpapi"
	"sportbook/internal/loyalty"
	"sportbook/internal/notify"
	"sportbook/internal/payment"
	"sportbook/internal/service"
	"sportbook/internal/store"
)

func main() {
	if err := run(); err != nil {
		slog.Error("fatal", "err", err)
		os.Exit(1)
	}
}

// run is the composition root: the only place where concrete types are wired together (DIP).
func run() error {
	cfg := config.Load()
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	db, err := connectWithRetry(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()
	if err := db.Migrate(ctx); err != nil {
		return err
	}

	bus := events.NewBus()
	notify.New(notify.InApp{Inbox: db}, notify.EmailLog{}).Register(bus)
	loyalty.NewAccrual(db, bus).Register()

	gateway := payment.NewSimulated()
	auth := service.NewAuth(db, cfg.JWTSecret)
	account := service.NewAccount(db, gateway)
	facade := booking.NewFacade(db, db, gateway, bus)

	if cfg.Seed {
		if err := seed(ctx, db, auth); err != nil {
			return err
		}
	}
	go background(ctx, db, bus)

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           httpapi.New(db, auth, account, facade, bus, cfg.UploadDir).Router(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	go func() {
		<-ctx.Done()
		sctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(sctx)
	}()
	slog.Info("listening", "addr", cfg.Addr)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func connectWithRetry(ctx context.Context, url string) (*store.Store, error) {
	var err error
	for i := 0; i < 30; i++ {
		var db *store.Store
		if db, err = store.Connect(ctx, url); err == nil {
			return db, nil
		}
		slog.Info("waiting for database", "err", err)
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(time.Second):
		}
	}
	return nil, err
}

// background completes finished bookings and publishes reminders for upcoming ones.
func background(ctx context.Context, db *store.Store, bus *events.Bus) {
	tick := time.NewTicker(time.Minute)
	defer tick.Stop()
	for {
		if err := db.CompletePast(ctx); err != nil {
			slog.Error("complete past", "err", err)
		}
		due, err := db.DueReminders(ctx)
		if err != nil {
			slog.Error("reminders", "err", err)
		}
		for _, d := range due {
			bus.Publish(ctx, events.Event{
				Type: events.ReminderDue, UserID: d.UserID, Ref: d.BookingID,
				Title: "Нагадування про тренування", Message: d.Title + " розпочнеться " + d.StartsAt.Local().Format("02.01 о 15:04") + ".",
			})
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}
