package bookoverflow

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"github.com/deployagram/deployagram-go-bookoverflow-godog-proxy-confluent-demo/internal/registry"
)

//go:embed schema/dont_forget_message.avsc
var suggestionSchema string

const publishTimeout = 30 * time.Second

// MessageProducer sends Kafka messages and waits for the broker to acknowledge them. A *kafka.Producer, wrapped by
// the producer type below, satisfies it.
type MessageProducer interface {
	ProduceSync(msg *kafka.Message) error
	Close()
}

// Config says where BookOverflow publishes and where it asks for books.
type Config struct {
	Brokers         []string
	Topic           string
	Registry        *registry.Client
	ClassicBooksURL string
	// WrapProducer, when set, wraps the producer. A test uses it to add Deployagram's producer.
	WrapProducer func(*kafka.Producer) MessageProducer
}

// App is BookOverflow: an HTTP handler that publishes each suggestion.
type App struct {
	cfg      Config
	producer MessageProducer
	schemaID int
}

// New connects the producer and registers the suggestion schema for the topic's value.
func New(cfg Config) (*App, error) {
	raw, err := kafka.NewProducer(&kafka.ConfigMap{"bootstrap.servers": joinBrokers(cfg.Brokers), "acks": "all"})
	if err != nil {
		return nil, err
	}
	var producer MessageProducer = syncProducer{raw}
	if cfg.WrapProducer != nil {
		producer = cfg.WrapProducer(raw)
	}
	ctx, cancel := context.WithTimeout(context.Background(), publishTimeout)
	defer cancel()
	id, err := cfg.Registry.Register(ctx, cfg.Topic+"-value", suggestionSchema)
	if err != nil {
		producer.Close()
		return nil, fmt.Errorf("register schema: %w", err)
	}
	return &App{cfg: cfg, producer: producer, schemaID: id}, nil
}

// Close stops the producer.
func (a *App) Close() {
	a.producer.Close()
}

// syncProducer adds a synchronous produce to the confluent producer: it waits for the delivery report.
type syncProducer struct {
	*kafka.Producer
}

// ProduceSync produces the message and returns the broker's error, if any.
func (p syncProducer) ProduceSync(msg *kafka.Message) error {
	delivery := make(chan kafka.Event, 1)
	if err := p.Producer.Produce(msg, delivery); err != nil {
		return err
	}
	sent := (<-delivery).(*kafka.Message)
	return sent.TopicPartition.Error
}

// Handler serves GET /BookOverflow/suggestion?email=...
func (a *App) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/BookOverflow/suggestion", a.handleSuggestion)
	return mux
}

func (a *App) handleSuggestion(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"message": "Method not allowed"})
		return
	}
	email := r.URL.Query().Get("email")
	if email == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "The email parameter is required"})
		return
	}
	book, err := fetchRandomBook(r.Context(), a.cfg.ClassicBooksURL)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": err.Error()})
		return
	}
	if err := a.publish(r.Context(), NewSuggestionMessage(email, book)); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, book)
}

// publish encodes the message with the registered schema and waits for the broker to acknowledge it.
func (a *App) publish(ctx context.Context, message SuggestionMessage) error {
	value, err := a.cfg.Registry.Encode(ctx, a.schemaID, message)
	if err != nil {
		return err
	}
	topic := a.cfg.Topic
	return a.producer.ProduceSync(&kafka.Message{
		TopicPartition: kafka.TopicPartition{Topic: &topic, Partition: kafka.PartitionAny},
		Value:          value,
	})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	data, _ := json.Marshal(body)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(data)
}

func joinBrokers(brokers []string) string {
	out := ""
	for i, b := range brokers {
		if i > 0 {
			out += ","
		}
		out += b
	}
	return out
}
