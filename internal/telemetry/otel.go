package telemetry

import (
	"context"
	"fmt"

	kittelemetry "github.com/tactenai/t10-modkit/telemetry"
	"github.com/tactenai/t10-modkit/telemetry/signals"
)

// SetupOTel wires endpoint (an OTLP/HTTP URL, such as http://localhost:4319,
// where the voice worker's compose.yml publishes its collector) up as this
// process's trace, metric and log pipeline, through t10-modkit's
// telemetry/signals, as the voice worker does. serviceName identifies this
// process in the backend.
//
// Call the returned shutdown func before the process exits (it flushes
// anything still buffered). Skipping SetupOTel entirely is also fine: every
// telemetry.* call already degrades to a correctly-propagating no-op without
// it, so this is purely additive (see the package doc).
func SetupOTel(ctx context.Context, serviceName, endpoint string) (shutdown func(context.Context) error, err error) {
	if _, ok := kittelemetry.EndpointURL(endpoint); !ok {
		return nil, fmt.Errorf("OTEL_EXPORTER_OTLP_ENDPOINT must be an OTLP/HTTP URL such as http://localhost:4319, not %q", endpoint)
	}
	return signals.Setup(ctx, kittelemetry.Config{Name: serviceName, Endpoint: endpoint, HostResource: true},
		signals.Options{Metrics: true, Logs: true})
}
