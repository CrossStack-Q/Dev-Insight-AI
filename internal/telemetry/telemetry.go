package telemetry

import (
	"log"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/sdk/trace"
)

func Init(cfg interface{}) {
	tp := trace.NewTracerProvider()
	otel.SetTracerProvider(tp)
	log.Println("📈 OpenTelemetry initialized")
}
