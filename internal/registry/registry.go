// Package registry encodes and decodes Avro messages in the Confluent wire format: a zero
// magic byte, a four-byte schema id, then the Avro binary. The schema is fetched from a Confluent
// Schema Registry by id, as the Java and Node demos do.
package registry

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/hamba/avro/v2"
)

// ErrNotConfluentWireFormat is returned when a message does not start with the magic byte and id.
var ErrNotConfluentWireFormat = errors.New("message is not in the Confluent wire format")

// Client talks to one Schema Registry.
type Client struct {
	baseURL string
	http    *http.Client
	schemas map[int]avro.Schema
}

// New returns a client for the registry at baseURL, for example "http://localhost:8081".
// baseTransport is captured when the package loads, so a test double that replaces http.DefaultTransport
// (gock) never intercepts the registry's own calls.
var baseTransport = http.DefaultTransport

func New(baseURL string) *Client {
	return &Client{baseURL: strings.TrimRight(baseURL, "/"), http: &http.Client{Transport: baseTransport}, schemas: map[int]avro.Schema{}}
}

// Register registers an Avro schema under subject, for example "<topic>-value", and returns its id.
func (c *Client) Register(ctx context.Context, subject, schema string) (int, error) {
	body, err := json.Marshal(map[string]string{"schema": schema, "schemaType": "AVRO"})
	if err != nil {
		return 0, err
	}
	var reply struct {
		ID int `json:"id"`
	}
	path := "/subjects/" + subject + "/versions"
	if err := c.do(ctx, http.MethodPost, path, body, &reply); err != nil {
		return 0, err
	}
	return reply.ID, nil
}

// Encode writes value with the schema registered under id.
func (c *Client) Encode(ctx context.Context, id int, value any) ([]byte, error) {
	schema, err := c.schemaFor(ctx, id)
	if err != nil {
		return nil, err
	}
	payload, err := avro.Marshal(schema, value)
	if err != nil {
		return nil, err
	}
	message := make([]byte, 5, 5+len(payload))
	message[0] = 0
	binary.BigEndian.PutUint32(message[1:5], uint32(id))
	return append(message, payload...), nil
}

// Decode reads a message into target, using the schema whose id the message carries.
func (c *Client) Decode(ctx context.Context, message []byte, target any) error {
	if len(message) < 5 || message[0] != 0 {
		return ErrNotConfluentWireFormat
	}
	id := int(binary.BigEndian.Uint32(message[1:5]))
	schema, err := c.schemaFor(ctx, id)
	if err != nil {
		return err
	}
	return avro.Unmarshal(schema, message[5:], target)
}

// SchemaID reads the schema id from a message, without decoding it.
func SchemaID(message []byte) (int, error) {
	if len(message) < 5 || message[0] != 0 {
		return 0, ErrNotConfluentWireFormat
	}
	return int(binary.BigEndian.Uint32(message[1:5])), nil
}

func (c *Client) schemaFor(ctx context.Context, id int) (avro.Schema, error) {
	if schema, ok := c.schemas[id]; ok {
		return schema, nil
	}
	var reply struct {
		Schema string `json:"schema"`
	}
	if err := c.do(ctx, http.MethodGet, fmt.Sprintf("/schemas/ids/%d", id), nil, &reply); err != nil {
		return nil, err
	}
	schema, err := avro.Parse(reply.Schema)
	if err != nil {
		return nil, fmt.Errorf("schema %d does not parse: %w", id, err)
	}
	c.schemas[id] = schema
	return schema, nil
}

func (c *Client) do(ctx context.Context, method, path string, body []byte, into any) error {
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reader)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/vnd.schemaregistry.v1+json")
	req.Header.Set("Accept", "application/vnd.schemaregistry.v1+json, application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	text, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("schema registry %s %s answered HTTP %d: %s", method, path, resp.StatusCode, text)
	}
	return json.Unmarshal(text, into)
}
