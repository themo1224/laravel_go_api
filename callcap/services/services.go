package services

import (
	"app/simulator"
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	Now      func() time.Time
	Dispatch func(string) (simulator.Receipt, error)
	Lookup   func(string) (simulator.Receipt, error)
}

func New(env *config.Env, app *laravel.App) Services {
	open := func() (*simulator.Provider, error) {
		return simulator.Open("storage/provider.sqlite")
	}
	return Services{
		Now: time.Now,
		Dispatch: func(id string) (simulator.Receipt, error) {
			p, err := open()
			if err != nil {
				return simulator.Receipt{}, err
			}
			defer p.Close()
			return p.Execute(id, simulator.Success)
		},
		Lookup: func(id string) (simulator.Receipt, error) {
			p, err := open()
			if err != nil {
				return simulator.Receipt{}, err
			}
			defer p.Close()
			return p.Lookup(id)
		},
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
