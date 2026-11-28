package bookoverflow_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"github.com/cucumber/godog"
	"github.com/deployagram/deployagram-go-bookoverflow-godog-proxy-confluent-demo/bookoverflow"
	"github.com/deployagram/deployagram-go-bookoverflow-godog-proxy-confluent-demo/internal/registry"
	"github.com/deployagram/deployagram-go/core"
	godogdeployagram "github.com/deployagram/deployagram-go/godog"
	"github.com/deployagram/deployagram-go/gotest"
	kafkaconfluent "github.com/deployagram/deployagram-go/kafka-confluent"
)

// scenarioState is one scenario's BookOverflow server, its topic and its last response.
type scenarioState struct {
	topic    string
	server   *httptest.Server
	response *http.Response
	lastBody []byte
	app      *bookoverflow.App
}

func initializeScenario(sc *godog.ScenarioContext) {
	s := &scenarioState{}
	godogdeployagram.Instrument(sc, godogdeployagram.Config{
		Name: "SuggestBookFeatures",
		ProxyConfig: func() map[string]string {
			return core.Route("BookOverflow", "ClassicBooks", "ClassicBooks/random",
				fmt.Sprintf("http://host.docker.internal:%d/ClassicBooks/random", classicPort))
		},
	})
	sc.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		*s = scenarioState{}
		return ctx, nil
	})
	sc.Step(`^ClassicBooks has a book$`, s.classicBooksHasABook)
	sc.Step(`^BookOverflow is running$`, s.bookOverflowIsRunning)
	sc.Step(`^a suggestion is requested for "([^"]*)"$`, s.aSuggestionIsRequestedFor)
	sc.Step(`^the response is (\d+)$`, s.theResponseIs)
	sc.Step(`^the response is the book$`, s.theResponseIsTheBook)
	sc.Step(`^the suggestion is on Kafka$`, s.theSuggestionIsOnKafka)
	sc.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		if s.server != nil {
			s.server.Close()
		}
		if s.app != nil {
			s.app.Close()
		}
		return ctx, nil
	})
}

// classicBooksHasABook: the ClassicBooks double is started once for the run and always answers with the same book.
func (s *scenarioState) classicBooksHasABook() error {
	return nil
}

func (s *scenarioState) bookOverflowIsRunning() error {
	// One exact topic per run: the broker creates it when it is first written to.
	s.topic = topicBase
	app, err := bookoverflow.New(bookoverflow.Config{
		Brokers:         kafkaBrokers(),
		Topic:           s.topic,
		Registry:        registry.New(registryURL()),
		ClassicBooksURL: classicBooksURL(),
		WrapProducer: func(p *kafka.Producer) bookoverflow.MessageProducer {
			return kafkaconfluent.NewProducer(p, gotest.Environment().Logger, "BookOverflow")
		},
	})
	if err != nil {
		return err
	}
	s.app = app
	s.server = serveOnAllInterfaces(app.Handler())
	return nil
}

func (s *scenarioState) aSuggestionIsRequestedFor(email string) error {
	req, err := http.NewRequest(http.MethodGet, viaProxy(s.server)+"/BookOverflow/suggestion?email="+email, nil)
	if err != nil {
		return err
	}
	return s.send(req)
}

func (s *scenarioState) send(req *http.Request) error {
	resp, err := testClient().Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	resp.Body = io.NopCloser(strings.NewReader(string(body)))
	s.response = resp
	s.lastBody = body
	return nil
}

func (s *scenarioState) theResponseIs(status int) error {
	if s.response.StatusCode != status {
		return fmt.Errorf("expected %d, got %d", status, s.response.StatusCode)
	}
	return nil
}

func (s *scenarioState) theResponseIsTheBook() error {
	var book bookoverflow.BookSuggestion
	if err := json.Unmarshal(s.lastBody, &book); err != nil {
		return err
	}
	if book.Name != refactoring.Name {
		return fmt.Errorf("expected the book %q, got %q", refactoring.Name, book.Name)
	}
	return nil
}

func (s *scenarioState) theSuggestionIsOnKafka() error {
	message, err := readOneSuggestion(s.topic)
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(message, expectedSuggestion) {
		return fmt.Errorf("expected %+v, got %+v", expectedSuggestion, message)
	}
	return nil
}
