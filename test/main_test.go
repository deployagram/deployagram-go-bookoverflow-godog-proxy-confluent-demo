package bookoverflow_test

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"testing"

	"github.com/deployagram/deployagram-go/environment"
	"github.com/deployagram/deployagram-go/gotest"
	kafkastack "github.com/deployagram/deployagram-go/kafka-stack"
)

// brokers and registryURL point at the Kafka stack that the run started.
var (
	brokers     []string
	registry_   string
	classicPort int
)

func kafkaBrokers() []string { return brokers }
func registryURL() string    { return registry_ }

// classicBooksURL is ClassicBooks as BookOverflow calls it: through the Proxy.
func classicBooksURL() string  { return gotest.Environment().ProxyURL + "" }
func testClient() *http.Client { return http.DefaultClient }

// TestMain starts the Collector and Proxy, then the Kafka stack and the ClassicBooks double, which listens on every
// interface so the Proxy can reach it.
func TestMain(m *testing.M) {
	os.Exit(gotest.MainWith(m, kafkastack.EnvironmentOptions(), startRun))
}

func startRun(ctx context.Context, env *environment.Environment) (func(), error) {
	stop, err := kafkastack.BeforeRun(ctx, env)
	if err != nil {
		return nil, err
	}
	brokers = []string{kafkastack.Current().Bootstrap}
	registry_ = kafkastack.Current().RegistryURL
	listener, err := net.Listen("tcp", "0.0.0.0:0")
	if err != nil {
		return nil, err
	}
	classicPort = listener.Addr().(*net.TCPAddr).Port
	double, err := startClassicBooksDoubleOn(listener, refactoring)
	if err != nil {
		return nil, fmt.Errorf("start ClassicBooks double: %w", err)
	}
	return func() { double.Close(); stop() }, nil
}
