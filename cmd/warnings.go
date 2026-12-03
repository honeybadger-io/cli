package cmd

import (
	"fmt"
	"io"
	"time"

	"github.com/honeybadger-io/api-go/apiv3"
)

// printWarnings writes each API response warning as one line to w, so people
// and agents know when a result is missing data (e.g. errors dropped while a
// project was rate limited). It goes to stderr so stdout stays parseable.
func printWarnings(w io.Writer, warnings []apiv3.ResponseWarning) {
	for _, warning := range warnings {
		window := warning.StartAt.UTC().Format(time.RFC3339) + " to " +
			warning.EndAt.UTC().Format(time.RFC3339)
		if warning.LimitPerMinute != nil {
			window += fmt.Sprintf(", limit %d/min", *warning.LimitPerMinute)
		}
		_, _ = fmt.Fprintf(w, "Warning (%s): %s (%s)\n", warning.Code, warning.Message, window)
	}
}
