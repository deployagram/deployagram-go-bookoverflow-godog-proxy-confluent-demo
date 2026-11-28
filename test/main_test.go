package bookoverflow_test

import (
	"context"
	"net/http"
	"os"
	"testing"

	kafkastack "github.com/deployagram/deployagram-go/kafka-stack"
)

// brokers and registryURL point at the Kafka stack that TestMain starts for the package.
var (
	brokers     []string
	registry_   string
	classicURL  string
)

func kafkaBrokers() []string { return brokers }
func registryURL() string    { return registry_ }
func classicBooksURL() string { return classicURL }
func testClient() *http.Client { return http.DefaultClient }

// TestMain starts a Kafka broker and Schema Registry, and the ClassicBooks double, for the package.
func TestMain(m *testing.M) {
	stack, err := kafkastack.Start(context.Background())
	if err != nil {
		os.Stderr.WriteString("could not start Kafka: " + err.Error() + "\n")
		os.Exit(1)
	}
	brokers = []string{stack.Bootstrap}
	registry_ = stack.RegistryURL
	double, err := startClassicBooksDouble("127.0.0.1:0", refactoring)
	if err != nil {
		os.Stderr.WriteString(err.Error() + "\n")
		os.Exit(1)
	}
	classicURL = double.URL
	code := m.Run()
	double.Close()
	stack.Stop()
	os.Exit(code)
}
