package bookoverflow_test

import (
	"testing"

	"github.com/cucumber/godog"
)

// TestSuggestBook runs the Gherkin scenarios in features/.
func TestSuggestBook(t *testing.T) {
	suite := godog.TestSuite{
		Name:                "suggest-book",
		ScenarioInitializer: initializeScenario,
		Options: &godog.Options{
			Format:   "pretty",
			Paths:    []string{"../features"},
			Strict:   true,
			TestingT: t,
		},
	}
	if suite.Run() != 0 {
		t.Fatal("the BookOverflow scenarios failed")
	}
}
