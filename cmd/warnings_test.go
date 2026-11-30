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
