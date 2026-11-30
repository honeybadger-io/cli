package cmd

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/honeybadger-io/api-go/apiv3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const rateLimitedWarningJSON = `{"code":"error_rate_limited","message":"Errors were dropped",` +
	`"start_at":"2026-01-01T00:00:00Z","end_at":"2026-01-01T01:00:00Z","limit_per_minute":100}`

const rateLimitedWarningLine = "Warning (error_rate_limited): Errors were dropped " +
	"(2026-01-01T00:00:00Z to 2026-01-01T01:00:00Z, limit 100/min)\n"

func TestPrintWarningsWritesNothingForNone(t *testing.T) {
	var buf bytes.Buffer
	printWarnings(&buf, nil)
	assert.Equal(t, "", buf.String())
}

func TestPrintWarningsWritesOneLineEach(t *testing.T) {
	var warnings []apiv3.ResponseWarning
	require.NoError(t, json.Unmarshal([]byte(`[`+rateLimitedWarningJSON+`,`+
		`{"code":"other","message":"Second",`+
		`"start_at":"2026-01-01T00:00:00Z","end_at":"2026-01-01T01:00:00Z"}]`), &warnings))

	var buf bytes.Buffer
	printWarnings(&buf, warnings)
	assert.Equal(t, rateLimitedWarningLine+
		"Warning (other): Second (2026-01-01T00:00:00Z to 2026-01-01T01:00:00Z)\n",
		buf.String())
}

// withWarning adds a meta block holding the rate-limited warning to a v3
// response body.
func withWarning(body string) string {
	return strings.TrimSuffix(body, "}") + `,"meta":{"warnings":[` + rateLimitedWarningJSON + `]}}`
}

func TestListCommandsPrintWarningsToStderr(t *testing.T) {
	cases := []struct {
		name string
		body string
		args []string
	}{
		{"alarms list", alarmsListBody, []string{"alarms", "list", "--project-id", "Xk9mZp"}},
		{"alarms history", alarmHistoryBody, []string{
			"alarms", "history", "--project-id", "Xk9mZp", "--id", "Qx7LmP2vRt9K",
		}},
		{"check-ins events", checkInEventsBody, []string{
			"check-ins", "events", "--project-id", "Xk9mZp", "--id", "Ck1nAb",
		}},
		{
			"deployments list",
			deploysListBody,
			[]string{"deployments", "list", "--project-id", "Xk9mZp"},
		},
		{"uptime outages", outagesBody, []string{
			"uptime", "outages", "--project-id", "Xk9mZp", "--site-id", siteID,
		}},
		{"uptime checks", uptimeChecksBody, []string{
			"uptime", "checks", "--project-id", "Xk9mZp", "--site-id", siteID,
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			plain, stderr, err := runCLIWithStderr(t, v3Env(newV3Server(t, ok(c.body))), c.args...)
			require.NoError(t, err)
			require.Equal(t, "", stderr)

			out, stderr, err := runCLIWithStderr(
				t,
				v3Env(newV3Server(t, ok(withWarning(c.body)))),
				c.args...)
			require.NoError(t, err)
			assert.Equal(t, rateLimitedWarningLine, stderr)
			assert.Equal(t, plain, out)
		})
	}
}
