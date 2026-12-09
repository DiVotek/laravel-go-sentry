package laravelsentry

import "github.com/getsentry/sentry-go"

// Option adjusts the Sentry client that Install initializes.
type Option func(*sentry.ClientOptions)

// BeforeSend runs on every issue before it is sent; return nil to drop it.
// Use it to strip personal data the application's errors may carry.
func BeforeSend(fn func(event *sentry.Event, hint *sentry.EventHint) *sentry.Event) Option {
	return func(o *sentry.ClientOptions) { o.BeforeSend = fn }
}

// BeforeSendLog runs on every log line before it is sent to Sentry Logs;
// return nil to drop it. Log attributes are sent as logged.
func BeforeSendLog(fn func(entry *sentry.Log) *sentry.Log) Option {
	return func(o *sentry.ClientOptions) { o.BeforeSendLog = fn }
}
