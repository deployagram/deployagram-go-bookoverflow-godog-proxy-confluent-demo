package bookoverflow

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// ClassicBooksError is returned when ClassicBooks does not answer with a book.
type ClassicBooksError struct {
	Status int
}

func (e *ClassicBooksError) Error() string {
	return fmt.Sprintf("ClassicBooks responded with HTTP %d", e.Status)
}

// fetchRandomBook asks ClassicBooks for a book: GET /ClassicBooks/random.
func fetchRandomBook(ctx context.Context, baseURL string) (BookSuggestion, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		strings.TrimRight(baseURL, "/")+"/ClassicBooks/random", nil)
	if err != nil {
		return BookSuggestion{}, err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return BookSuggestion{}, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return BookSuggestion{}, err
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return BookSuggestion{}, &ClassicBooksError{Status: resp.StatusCode}
	}
	var book BookSuggestion
	if err := json.Unmarshal(body, &book); err != nil {
		return BookSuggestion{}, err
	}
	return book, nil
}
