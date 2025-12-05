package main

import (
    "context"
    "fmt"
    "log"
    "time"

    "go.opentelemetry.io/otel"
    "go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
    "go.opentelemetry.io/otel/sdk/resource"
    sdktrace "go.opentelemetry.io/otel/sdk/trace"
    semconv "go.opentelemetry.io/otel/semconv/v1.21.0"
    "google.golang.org/grpc"
)

func initTracer() func() {
    ctx := context.Background()

    exporter, err := otlptracegrpc.New(ctx,
        otlptracegrpc.WithInsecure(), // jika tidak pakai TLS
        otlptracegrpc.WithEndpoint("10.8.60.123:4317"), // ganti dengan Signoz OTLP collector endpoint
        otlptracegrpc.WithDialOption(grpc.WithBlock()),
    )
    if err != nil {
        log.Fatalf("failed to create exporter: %v", err)
    }

    res, err := resource.New(ctx,
        resource.WithAttributes(
            semconv.ServiceNameKey.String("my-go-service"),
        ),
    )
    if err != nil {
        log.Fatalf("failed to create resource: %v", err)
    }

    bsp := sdktrace.NewBatchSpanProcessor(exporter)
    tracerProvider := sdktrace.NewTracerProvider(
        sdktrace.WithSpanProcessor(bsp),
        sdktrace.WithResource(res),
    )

    otel.SetTracerProvider(tracerProvider)

    return func() {
        _ = tracerProvider.Shutdown(ctx)
    }
}

func main() {
    shutdown := initTracer()
    defer shutdown()

    tracer := otel.Tracer("example-tracer")

    // Memulai span root
    ctx, span := tracer.Start(context.Background(), "main-span")
    fmt.Println("Program started, tracing to SigNoz...")
    time.Sleep(2 * time.Second)
    span.AddEvent("Finished sleeping")
    span.End()

    // Sub-span contoh
    _, subSpan := tracer.Start(ctx, "sub-task")
    time.Sleep(1 * time.Second)
    subSpan.End()

    fmt.Println("Tracing finished, cek Signoz UI!")
}
