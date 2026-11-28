Feature: Suggest a book
  BookOverflow asks ClassicBooks for a book, publishes the suggestion to Kafka, and answers with the book.

  Scenario: a suggestion is published
    Given ClassicBooks has a book
    And BookOverflow is running
    When a suggestion is requested for "vitest@nodejs.com"
    Then the response is 200
    And the response is the book
    And the suggestion is on Kafka

  Scenario: a request without an email is refused
    Given ClassicBooks has a book
    And BookOverflow is running
    When a suggestion is requested for ""
    Then the response is 400
