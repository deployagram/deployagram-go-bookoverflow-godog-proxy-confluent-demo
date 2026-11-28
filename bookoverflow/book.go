// Package bookoverflow suggests a random book and publishes the suggestion to Kafka. It mirrors the Java and
// Node BookOverflow demos: GET /BookOverflow/suggestion asks ClassicBooks for a book, publishes the suggestion,
// and answers with the book.
package bookoverflow

// BookSuggestion is a book, as ClassicBooks returns it and BookOverflow returns it to its caller.
type BookSuggestion struct {
	Name    string   `json:"name" avro:"name"`
	Edition string   `json:"edition" avro:"edition"`
	Format  string   `json:"format" avro:"format"`
	Authors []string `json:"authors" avro:"authors"`
}

// SuggestionMessage is the message published to Kafka: the reader's email, and the book. It matches the
// Avro schema on the topic.
type SuggestionMessage struct {
	Email      string         `json:"email" avro:"email"`
	Suggestion BookSuggestion `json:"suggestion" avro:"suggestion"`
}

// NewSuggestionMessage builds the message for a reader and a book.
func NewSuggestionMessage(email string, book BookSuggestion) SuggestionMessage {
	return SuggestionMessage{Email: email, Suggestion: book}
}
