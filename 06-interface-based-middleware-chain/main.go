package main

import (
	"context"
	"fmt"
	"log"
	"time"
)

type Event struct {
	ID        string
	Type      string
	Timestamp time.Time
	Payload   map[string]any
}

type Processor interface {
	Process(ctx context.Context, e Event) ([]Event, error)
}
type MetricCollector struct {
	latency int
	count   int
}
type Middleware func(Processor) Processor
type LoggerPocessor struct {
	next Processor
	log  *log.Logger
}
type ValidationProcessor struct {
	next            Processor
	metricCollector *MetricCollector
}
type FinalProcessor struct{}

func (fp *FinalProcessor) Process(ctx context.Context, e Event) ([]Event, error) {
	switch {
	case ctx.Err() != nil:
		return nil, ctx.Err()
	default:
		//loop over the event payload and print it
		for key, value := range e.Payload {
			fmt.Printf("%s: %v\n", key, value)
		}
		return []Event{e}, nil
	}
}

type loggerOption func(*LoggerPocessor)

func withLogger(log *log.Logger) loggerOption {
	return func(lp *LoggerPocessor) {
		lp.log = log
	}
}
func (lp *LoggerPocessor) Process(ctx context.Context, e Event) ([]Event, error) {
	lp.log.Printf("processing event %s", e.ID)
	return lp.next.Process(ctx, e)
}

type validationOption func(*ValidationProcessor)

func withMetricCollector(metricCollector *MetricCollector) validationOption {
	return func(vp *ValidationProcessor) {
		vp.metricCollector = metricCollector
	}
}
func (vp *ValidationProcessor) Process(ctx context.Context, e Event) ([]Event, error) {
	switch {
	case ctx.Err() != nil:
		return nil, ctx.Err()
	case e.Type == "error":
		// this is wrong very wrong shared state
		// should be deepcopied first mutated and then reassigned
		if e.Payload == nil {
			e.Payload = make(map[string]any)
		}
		e.Payload["validation"] = "failure"
		return nil, fmt.Errorf("validation failed")
	default:
		if e.Payload == nil {
			e.Payload = make(map[string]any)
		}
		e.Payload["validation"] = "success"
		return vp.next.Process(ctx, e)
	}
}

func NewValidationProcessor(next Processor, opts ...validationOption) Processor {
	vp := &ValidationProcessor{
		next: next,
	}

	for _, opt := range opts {
		opt(vp)
	}

	return vp
}
func NewLoggerProcessor(next Processor, opts ...loggerOption) Processor {
	lp := &LoggerPocessor{
		next: next,
	}
	for _, opt := range opts {
		opt(lp)
	}
	return lp
}
func Logger(opts ...loggerOption) Middleware {
	return func(next Processor) Processor {
		return NewLoggerProcessor(next, opts...)
	}
}
func Validation(opts ...validationOption) Middleware {
	return func(next Processor) Processor {
		return NewValidationProcessor(next, opts...)
	}
}

type ChainBuilder struct {
	chain []Middleware
}

func (cb *ChainBuilder) Add(m Middleware) {
	cb.chain = append(cb.chain, m)
}

func (cb *ChainBuilder) Build(final Processor) Processor {
	p := final

	for i := len(cb.chain) - 1; i >= 0; i-- {
		p = cb.chain[i](p)
	}

	return p
}

func main() {
	cb := &ChainBuilder{}

	cb.Add(Logger(
		withLogger(log.New(log.Writer(), "logger: ", log.Lshortfile)),
	))
	cb.Add(Validation(
		withMetricCollector(&MetricCollector{}),
	))

	pipeline := cb.Build(&FinalProcessor{})
	pipeline.Process(context.Background(), Event{})
}
