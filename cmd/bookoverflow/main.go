// Command bookoverflow serves GET /BookOverflow/suggestion and publishes each suggestion to Kafka.
//
// Settings come from the environment:
//
//	KAFKA_BROKERS        comma-separated brokers (default localhost:9092)
//	SCHEMA_REGISTRY_URL  the Confluent Schema Registry (default http://localhost:8081)
//	CLASSIC_BOOKS_URL    ClassicBooks (default http://localhost:9050)
//	PORT                 the HTTP port (default 8081)
package main

import (
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/deployagram/deployagram-go-bookoverflow-godog-proxy-confluent-demo/bookoverflow"
	"github.com/deployagram/deployagram-go-bookoverflow-godog-proxy-confluent-demo/internal/registry"
)

// topic is Deployagram's qualified name for the cross-org topic. "__COLON__" stands in for ":".
const topic = "ORG_ctm_01m1j08sx96792d2tysabvyadp__COLON__SuppliedSuggestionsTopic"

func main() {
	app, err := bookoverflow.New(bookoverflow.Config{
		Brokers:         strings.Split(env("KAFKA_BROKERS", "localhost:9092"), ","),
		Topic:           topic,
		Registry:        registry.New(env("SCHEMA_REGISTRY_URL", "http://localhost:8081")),
		ClassicBooksURL: env("CLASSIC_BOOKS_URL", "http://localhost:9050"),
	})
	if err != nil {
		log.Fatal(err)
	}
	defer app.Close()
	addr := ":" + env("PORT", "8081")
	log.Printf("BookOverflow on %s", addr)
	log.Fatal(http.ListenAndServe(addr, app.Handler()))
}

func env(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}
