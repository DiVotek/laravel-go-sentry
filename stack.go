package laravelsentry

import (
	"strings"

	"github.com/getsentry/sentry-go"
)

const ownModule = "github.com/DiVotek/laravel-go-sentry"

// trimReporting ends each stack at the code that met the error. The stack is taken inside Report, so
// without this its innermost frames are this package and Laravel's reporting, the same for every
// issue, and that is the line an issue tracker shows as the place of the error.
func trimReporting(event *sentry.Event, _ *sentry.EventHint) *sentry.Event {
	for i := range event.Exception {
		if stack := event.Exception[i].Stacktrace; stack != nil {
			stack.Frames = withoutReporting(stack.Frames)
		}
	}

	return event
}

// withoutReporting drops the innermost frames that belong to reporting: this package's, then every
// function named for it (Laravel's Report, an application's own report helper around it). A stack
// that doesn't end in this package came with the error itself, as a panic's does, and stays whole.
func withoutReporting(frames []sentry.Frame) []sentry.Frame {
	end := len(frames)
	for end > 0 && frames[end-1].Module == ownModule {
		end--
	}
	if end == len(frames) {
		return frames
	}
	for end > 0 && isReporting(frames[end-1].Function) {
		end--
	}
	if end == 0 {
		return frames
	}

	return frames[:end]
}

func isReporting(function string) bool {
	switch function[strings.LastIndex(function, ".")+1:] {
	case "report", "Report", "ReportFailure":
		return true
	}

	return false
}
