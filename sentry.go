// Package laravelsentry sends a Laravel for Go application's errors to Sentry.
//
// One call in bootstrap/app.go wires it:
//
//	func Options() laravel.Options {
//		opts := laravel.Options{ /* ... */ }
//		laravelsentry.Install(&opts)
//		return opts
//	}
//
// It reads SENTRY_DSN, SENTRY_ENVIRONMENT (else APP_ENV) and SENTRY_RELEASE
// from the application's environment. With SENTRY_DSN empty nothing is sent.
package laravelsentry

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/getsentry/sentry-go"
	sentryslog "github.com/getsentry/sentry-go/slog"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/log"
	"go.laravel.com/web"
)

// Install adds Sentry to opts. It wraps the LogHandler and Errors.Report the
// application already set, so call it after filling opts.
func Install(opts *laravel.Options, options ...Option) {
	logHandler := opts.LogHandler
	opts.LogHandler = func(next slog.Handler, env *config.Env) (slog.Handler, error) {
		if logHandler != nil {
			var err error
			if next, err = logHandler(next, env); err != nil {
				return nil, err
			}
		}
		return withSentry(next, env, options)
	}

	report := opts.Errors.Report
	opts.Errors.Report = func(ctx context.Context, err error) {
		capture(ctx, err)
		if report != nil {
			report(ctx, err)
		}
	}
}

// withSentry initializes the client here rather than in services: Laravel
// builds the logger before services, and Sentry's slog handler binds to the
// client that exists when the handler is made.
func withSentry(next slog.Handler, env *config.Env, options []Option) (slog.Handler, error) {
	dsn := env.String("SENTRY_DSN", "")
	if dsn == "" {
		return next, nil
	}

	// A sync transport sends each issue before Report returns, so a deploy
	// that stops the server right after a failure doesn't lose it.
	transport := sentry.NewHTTPSyncTransport()
	transport.Timeout = 3 * time.Second

	client := sentry.ClientOptions{
		Dsn:         dsn,
		Environment: env.String("SENTRY_ENVIRONMENT", env.String("APP_ENV", "production")),
		Release:     env.String("SENTRY_RELEASE", ""),
		Transport:   transport,
	}
	for _, option := range options {
		option(&client)
	}

	err := sentry.Init(client)
	if err != nil {
		return nil, err
	}

	// Error lines go to Sentry Logs; issues with a stack come from Report, so
	// a failure is not counted twice as an issue.
	errorLines := sentryslog.Option{
		LogLevel: []slog.Level{slog.LevelError},
	}.NewSentryHandler(context.Background())

	return slog.NewMultiHandler(next, web.LogHandler(errorLines)), nil
}

// visitorLeft reports whether err is only the request ending because its visitor went away. Laravel
// skips such an error when a handler returns it, but not when code passes it to Report. A route's
// timeout or a shutdown ends the request with a cause of its own, and those errors are kept.
func visitorLeft(ctx context.Context, err error) bool {
	_, isRequest := ctx.(*web.Request)

	return isRequest && errors.Is(err, context.Canceled) && context.Cause(ctx) == context.Canceled
}

func capture(ctx context.Context, err error) {
	if visitorLeft(ctx, err) {
		return
	}
	sentry.WithScope(func(scope *sentry.Scope) {
		scope.AddEventProcessor(trimReporting)
		if id := web.RequestID(ctx); id != "" {
			scope.SetTag("request_id", id)
		}
		if r, ok := ctx.(*web.Request); ok {
			if route := r.Route(); route.URI != "" {
				scope.SetTag("route", route.URI)
				if route.Name != "" {
					scope.SetTag("route_name", route.Name)
				}
			}
		}
		for _, attr := range log.Attrs(ctx) {
			scope.SetTag(attr.Key, attr.Value.String())
		}

		sentry.CaptureException(err)
	})
}
