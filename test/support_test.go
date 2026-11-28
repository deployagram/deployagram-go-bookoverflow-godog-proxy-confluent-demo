package bookoverflow_test

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"time"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"github.com/deployagram/deployagram-go-bookoverflow-godog-proxy-confluent-demo/bookoverflow"
	"github.com/deployagram/deployagram-go-bookoverflow-godog-proxy-confluent-demo/internal/registry"
)

// topicBase is Deployagram's qualified name for the cross-org topic BookOverflow writes to.
const topicBase = "ORG_ctm_01m1j08sx96792d2tysabvyadp__COLON__SuppliedSuggestionsTopic"

var refactoring = bookoverflow.BookSuggestion{
	Name:    "Refactoring",
	Edition: "1st",
	Format:  "paperback",
	Authors: []string{"Fowler Martin", "Beck Kent"},
}

var expectedSuggestion = bookoverflow.SuggestionMessage{
	Email:      "vitest@nodejs.com",
	Suggestion: refactoring,
}

// startClassicBooksDoubleOn starts the double on an existing listener.
func startClassicBooksDoubleOn(listener net.Listener, book bookoverflow.BookSuggestion) (*httptest.Server, error) {
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/ClassicBooks/random" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(book)
	}))
	server.Listener.Close()
	server.Listener = listener
	server.Start()
	return server, nil
}

// startClassicBooksDouble answers GET /ClassicBooks/random with book. It listens on every interface, so the Proxy can
// reach it through host.docker.internal.
func startClassicBooksDouble(listenAddr string, book bookoverflow.BookSuggestion) (*httptest.Server, error) {
	listener, err := net.Listen("tcp", listenAddr)
	if err != nil {
		return nil, err
	}
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/ClassicBooks/random" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(book)
	}))
	server.Listener.Close()
	server.Listener = listener
	server.Start()
	return server, nil
}

// createTopic creates a topic of its own for one scenario.
func createTopic(topic string) error {
	admin, err := kafka.NewAdminClient(&kafka.ConfigMap{"bootstrap.servers": kafkaBrokers()[0]})
	if err != nil {
		return err
	}
	defer admin.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	results, err := admin.CreateTopics(ctx, []kafka.TopicSpecification{{Topic: topic, NumPartitions: 1, ReplicationFactor: 1}})
	if err != nil {
		return err
	}
	if e := results[0].Error; e.Code() != kafka.ErrNoError {
		return e
	}
	return nil
}

// readOneSuggestion reads the first message on topic from the beginning, and decodes it.
func readOneSuggestion(topic string) (bookoverflow.SuggestionMessage, error) {
	consumer, err := kafka.NewConsumer(&kafka.ConfigMap{
		"bootstrap.servers":  kafkaBrokers()[0],
		"group.id":           "reader-" + topic,
		"auto.offset.reset":  "earliest",
		"enable.auto.commit": false,
	})
	if err != nil {
		return bookoverflow.SuggestionMessage{}, err
	}
	defer consumer.Close()
	if err := consumer.Subscribe(topic, nil); err != nil {
		return bookoverflow.SuggestionMessage{}, err
	}
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		msg, err := consumer.ReadMessage(500 * time.Millisecond)
		if err != nil {
			continue
		}
		var decoded bookoverflow.SuggestionMessage
		err = registry.New(registryURL()).Decode(context.Background(), msg.Value, &decoded)
		return decoded, err
	}
	return bookoverflow.SuggestionMessage{}, context.DeadlineExceeded
}
