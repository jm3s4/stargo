package stream

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	stdhttp "net/http"
	"strings"
	"time"

	"go.starlark.net/starlark"
	"go.starlark.net/starlarkstruct"

	"github.com/ju4n97/stargo/internal/runtime"
	core "github.com/ju4n97/stargo/internal/schema"
	stdlibschema "github.com/ju4n97/stargo/internal/stdlib/schema"
)

// Type categorizes the streaming wire protocol.
type Type int

// Supported streaming types.
const (
	TypeSSE Type = iota
	TypeNDJSON
	TypeRaw
)

// Value wraps an active streaming protocol descriptor as a Starlark value.
type Value struct {
	StreamType  Type
	Source      starlark.Value
	Event       string
	Retry       string
	Heartbeat   time.Duration
	FlushEvery  int
	Schema      core.Schema
	ContentType string
}

// String implements [Starlark.Value].
func (sv *Value) String() string {
	return fmt.Sprintf("<Stream %v>", sv.StreamType)
}

// Type implements [Starlark.Value].
func (sv *Value) Type() string {
	return "Stream"
}

// Freeze implements [Starlark.Value].
func (sv *Value) Freeze() {
}

// Truth implements [Starlark.Value].
func (sv *Value) Truth() starlark.Bool {
	return starlark.True
}

// Hash implements [Starlark.Value].
func (sv *Value) Hash() (uint32, error) {
	return 0, errors.New("unhashable type: Stream")
}

// ExtractStream retrieves a StreamValue from a Starlark value if present.
func ExtractStream(val starlark.Value) (*Value, bool) {
	if sv, ok := val.(*Value); ok {
		return sv, true
	}
	return nil, false
}

// WriteResponse executes the streaming protocol against an active HTTP response writer.
func (sv *Value) WriteResponse(writer stdhttp.ResponseWriter, req *stdhttp.Request) error {
	flusher, _ := writer.(stdhttp.Flusher)

	switch sv.StreamType {
	case TypeSSE:
		return sv.writeSSE(writer, req, flusher)
	case TypeNDJSON:
		return sv.writeNDJSON(writer, req, flusher)
	case TypeRaw:
		return sv.writeRaw(writer, req, flusher)
	default:
		return fmt.Errorf("unsupported stream type: %v", sv.StreamType)
	}
}

// streamMsg transfers an item yielded by the Starlark iterator to the SSE writer loop.
type streamMsg struct {
	item starlark.Value
	ok   bool
}

// writeSSE streams Server-Sent Events with periodic keep-alive heartbeats.
func (sv *Value) writeSSE(writer stdhttp.ResponseWriter, req *stdhttp.Request, flusher stdhttp.Flusher) error {
	writer.Header().Set("Content-Type", "text/event-stream")
	writer.Header().Set("Cache-Control", "no-cache")
	writer.Header().Set("Connection", "keep-alive")
	writer.WriteHeader(stdhttp.StatusOK)
	if flusher != nil {
		flusher.Flush()
	}

	iterable, ok := sv.Source.(starlark.Iterable)
	if !ok {
		return errors.New("stream.sse: source must be iterable")
	}

	iter := iterable.Iterate()
	defer iter.Done()

	var ticker *time.Ticker
	if sv.Heartbeat > 0 {
		ticker = time.NewTicker(sv.Heartbeat)
		defer ticker.Stop()
	}

	msgChan := make(chan streamMsg)
	go func() {
		defer close(msgChan)
		var item starlark.Value
		for iter.Next(&item) {
			select {
			case <-req.Context().Done():
				return
			case msgChan <- streamMsg{item: item, ok: true}:
			}
		}
	}()

	for {
		var tickerChan <-chan time.Time
		if ticker != nil {
			tickerChan = ticker.C
		}

		select {
		case <-req.Context().Done():
			return req.Context().Err()

		case <-tickerChan:
			if _, err := io.WriteString(writer, ": heartbeat\n\n"); err != nil {
				return err
			}
			if flusher != nil {
				flusher.Flush()
			}

		case msg, ok := <-msgChan:
			if !ok {
				return nil
			}

			payloadBytes, err := sv.encodePayload(msg.item)
			if err != nil {
				return err
			}

			var sb strings.Builder
			if sv.Retry != "" {
				fmt.Fprintf(&sb, "retry: %s\n", sv.Retry)
			}
			if sv.Event != "" {
				fmt.Fprintf(&sb, "event: %s\n", sv.Event)
			}
			fmt.Fprintf(&sb, "data: %s\n\n", string(payloadBytes))

			if _, err := io.WriteString(writer, sb.String()); err != nil {
				return err
			}
			if flusher != nil {
				flusher.Flush()
			}
		}
	}
}

// encodePayload transforms a Starlark value into masked wire bytes for streaming.
func (sv *Value) encodePayload(item starlark.Value) ([]byte, error) {
	goVal, err := runtime.ToGoValue(item)
	if err != nil {
		return nil, err
	}

	if sv.Schema != nil {
		goVal = sv.Schema.Mask(goVal)
	}

	switch v := goVal.(type) {
	case string:
		return []byte(v), nil
	case []byte:
		return v, nil
	default:
		return json.Marshal(goVal)
	}
}

// writeNDJSON streams newline-delimited JSON records with periodic socket flushing.
func (sv *Value) writeNDJSON(writer stdhttp.ResponseWriter, req *stdhttp.Request, flusher stdhttp.Flusher) error {
	writer.Header().Set("Content-Type", "application/x-ndjson")
	writer.WriteHeader(stdhttp.StatusOK)

	iterable, ok := sv.Source.(starlark.Iterable)
	if !ok {
		return errors.New("stream.ndjson: source must be iterable")
	}

	iter := iterable.Iterate()
	defer iter.Done()

	flushEvery := sv.FlushEvery
	if flushEvery <= 0 {
		flushEvery = 1
	}

	count := 0
	var item starlark.Value
	for {
		select {
		case <-req.Context().Done():
			return req.Context().Err()
		default:
		}

		if !iter.Next(&item) {
			break
		}

		goVal, err := runtime.ToGoValue(item)
		if err != nil {
			return err
		}

		if sv.Schema != nil {
			goVal = sv.Schema.Mask(goVal)
		}

		encoded, err := json.Marshal(goVal)
		if err != nil {
			return err
		}

		if _, err := writer.Write(append(encoded, '\n')); err != nil {
			return err
		}

		count++
		if count%flushEvery == 0 && flusher != nil {
			flusher.Flush()
		}
	}

	if flusher != nil {
		flusher.Flush()
	}

	return nil
}

// writeRaw pipes raw bytes directly to the HTTP response writer.
func (sv *Value) writeRaw(writer stdhttp.ResponseWriter, req *stdhttp.Request, flusher stdhttp.Flusher) error {
	ct := sv.ContentType
	if ct == "" {
		ct = "application/octet-stream"
	}
	writer.Header().Set("Content-Type", ct)
	writer.WriteHeader(stdhttp.StatusOK)

	if iterable, ok := sv.Source.(starlark.Iterable); ok {
		iter := iterable.Iterate()
		defer iter.Done()

		var item starlark.Value
		for iter.Next(&item) {
			select {
			case <-req.Context().Done():
				return req.Context().Err()
			default:
			}

			switch v := item.(type) {
			case starlark.String:
				if _, err := io.WriteString(writer, v.GoString()); err != nil {
					return err
				}
			case starlark.Bytes:
				if _, err := writer.Write([]byte(string(v))); err != nil {
					return err
				}
			}

			if flusher != nil {
				flusher.Flush()
			}
		}
	}

	return nil
}

// Module exports the Starlark environment for @std//stream.star.
func Module() starlark.StringDict {
	return starlark.StringDict{
		"stream": starlarkstruct.FromStringDict(starlark.String("stream"), starlark.StringDict{
			"sse":    starlark.NewBuiltin("stream.sse", builtinSSE),
			"ndjson": starlark.NewBuiltin("stream.ndjson", builtinNDJSON),
			"raw":    starlark.NewBuiltin("stream.raw", builtinRaw),
		}),
	}
}

// builtinSSE configures an SSE stream from an iterable source.
func builtinSSE(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var source starlark.Value
	var event, retry, heartbeatStr string
	var schemaVal starlark.Value

	if err := starlark.UnpackArgs(b.Name(), args, kwargs,
		"source", &source,
		"event?", &event,
		"retry?", &retry,
		"heartbeat?", &heartbeatStr,
		"schema?", &schemaVal,
	); err != nil {
		return nil, err
	}

	heartbeat := 15 * time.Second
	if heartbeatStr != "" {
		d, err := time.ParseDuration(heartbeatStr)
		if err != nil {
			return nil, fmt.Errorf("stream.sse: invalid heartbeat duration %q: %w", heartbeatStr, err)
		}
		heartbeat = d
	}

	var targetSchema core.Schema
	if schemaVal != nil && schemaVal != starlark.None {
		s, err := stdlibschema.ExtractSchema(schemaVal)
		if err != nil {
			return nil, fmt.Errorf("stream.sse: schema: %w", err)
		}
		targetSchema = s
	}

	return &Value{
		StreamType: TypeSSE,
		Source:     source,
		Event:      event,
		Retry:      retry,
		Heartbeat:  heartbeat,
		Schema:     targetSchema,
		FlushEvery: 1,
	}, nil
}

// builtinNDJSON configures an NDJSON stream from an iterable source.
func builtinNDJSON(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var source starlark.Value
	flushEvery := 1
	var schemaVal starlark.Value

	if err := starlark.UnpackArgs(b.Name(), args, kwargs,
		"source", &source,
		"flush_every?", &flushEvery,
		"schema?", &schemaVal,
	); err != nil {
		return nil, err
	}

	var targetSchema core.Schema
	if schemaVal != nil && schemaVal != starlark.None {
		s, err := stdlibschema.ExtractSchema(schemaVal)
		if err != nil {
			return nil, fmt.Errorf("stream.ndjson: schema: %w", err)
		}
		targetSchema = s
	}

	return &Value{
		StreamType: TypeNDJSON,
		Source:     source,
		FlushEvery: flushEvery,
		Schema:     targetSchema,
	}, nil
}

// builtinRaw configures a raw binary stream from an iterable source.
func builtinRaw(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var source starlark.Value
	contentType := "application/octet-stream"

	if err := starlark.UnpackArgs(b.Name(), args, kwargs,
		"source", &source,
		"content_type?", &contentType,
	); err != nil {
		return nil, err
	}

	return &Value{
		StreamType:  TypeRaw,
		Source:      source,
		ContentType: contentType,
		FlushEvery:  1,
	}, nil
}
