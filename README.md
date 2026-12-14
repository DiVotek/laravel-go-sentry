# laravel-go-sentry

Sends a [Laravel for Go](https://go.laravel.com) application's errors to [Sentry](https://sentry.io), the same way in every DiVotek project.

```shell
go get github.com/DiVotek/laravel-go-sentry
```

Call `Install` in `bootstrap/app.go` after filling the options. It wraps the `LogHandler` and `Errors.Report` you already set instead of replacing them:

```go
func Options() laravel.Options {
	opts := laravel.Options{
		// ...
	}
	laravelsentry.Install(&opts)
	return opts
}
```

## What reaches Sentry

- **Issues.** Every server error Laravel reports (a failed request, `r.Report`, `laravel.Report`, a failed command, queued job or scheduled task) becomes an issue with a stack. Each issue is tagged with `request_id`, `route`, `route_name` and the values added to the request context. The stack ends at the code that met the error, without the reporting calls themselves. Client errors (4xx) are never reported, nor is a canceled request whose visitor left, even when code passes that error to `Report`; to drop more, use `Errors.Ignore`.
- **Logs.** Every `error`-level log line goes to Sentry Logs with the request ID, job or task.

## Options

`Install` takes options for the Sentry client:

- `BeforeSend(fn)` runs on every issue before it is sent; return `nil` to drop it.
- `BeforeSendLog(fn)` does the same for each log line sent to Sentry Logs. Log attributes are sent as logged, so strip customer data here.

```go
laravelsentry.Install(&opts, laravelsentry.BeforeSendLog(func(l *sentry.Log) *sentry.Log {
	delete(l.Attributes, "email")
	return l
}))
```

## Environment

| Variable | Default | |
|---|---|---|
| `SENTRY_DSN` | empty | Empty sends nothing (development, tests). An invalid DSN stops the application from starting. |
| `SENTRY_ENVIRONMENT` | `APP_ENV`, else `production` | |
| `SENTRY_RELEASE` | the build's VCS revision | Set it at deploy, for example to the commit SHA. |

## Traces

Not part of this package. Laravel exports traces over OTLP; point it at Sentry with `OTEL_EXPORTER_OTLP_TRACES_ENDPOINT` and `OTEL_EXPORTER_OTLP_TRACES_HEADERS` (see Laravel's tracing guide, section Sentry).
