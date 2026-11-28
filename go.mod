module github.com/deployagram/deployagram-go-bookoverflow-godog-proxy-confluent-demo

go 1.26.10

require (
	github.com/confluentinc/confluent-kafka-go/v2 v2.16.1
	github.com/cucumber/godog v0.16.0
	github.com/deployagram/deployagram-go/kafka-stack v0.0.0
	github.com/hamba/avro/v2 v2.31.0
)

require (
	github.com/cucumber/gherkin/go/v42 v42.0.0 // indirect
	github.com/cucumber/messages/go/v34 v34.2.0 // indirect
	github.com/deployagram/deployagram-go/api v0.0.0 // indirect
	github.com/deployagram/deployagram-go/environment v0.0.0 // indirect
	github.com/deployagram/deployagram-go/logger-client v0.0.0 // indirect
	github.com/go-viper/mapstructure/v2 v2.5.0 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/hashicorp/go-immutable-radix v1.3.1 // indirect
	github.com/hashicorp/go-memdb v1.3.5 // indirect
	github.com/hashicorp/golang-lru v0.5.4 // indirect
	github.com/json-iterator/go v1.1.12 // indirect
	github.com/modern-go/concurrent v0.0.0-20180306012644-bacd9c7ef1dd // indirect
	github.com/modern-go/reflect2 v1.0.2 // indirect
	github.com/spf13/pflag v1.0.10 // indirect
)

// Until the packages are published, each is built from the local library.
replace (
	github.com/deployagram/deployagram-go/api => ../../../LANGUAGES/go/deployagram-go/api
	github.com/deployagram/deployagram-go/core => ../../../LANGUAGES/go/deployagram-go/core
	github.com/deployagram/deployagram-go/environment => ../../../LANGUAGES/go/deployagram-go/environment
	github.com/deployagram/deployagram-go/ginkgo => ../../../LANGUAGES/go/deployagram-go/ginkgo
	github.com/deployagram/deployagram-go/gock => ../../../LANGUAGES/go/deployagram-go/gock
	github.com/deployagram/deployagram-go/godog => ../../../LANGUAGES/go/deployagram-go/godog
	github.com/deployagram/deployagram-go/gotest => ../../../LANGUAGES/go/deployagram-go/gotest
	github.com/deployagram/deployagram-go/httpmock => ../../../LANGUAGES/go/deployagram-go/httpmock
	github.com/deployagram/deployagram-go/kafka-confluent => ../../../LANGUAGES/go/deployagram-go/kafka-confluent
	github.com/deployagram/deployagram-go/kafka-franzgo => ../../../LANGUAGES/go/deployagram-go/kafka-franzgo
	github.com/deployagram/deployagram-go/kafka-kafkago => ../../../LANGUAGES/go/deployagram-go/kafka-kafkago
	github.com/deployagram/deployagram-go/kafka-sarama => ../../../LANGUAGES/go/deployagram-go/kafka-sarama
	github.com/deployagram/deployagram-go/kafka-stack => ../../../LANGUAGES/go/deployagram-go/kafka-stack
	github.com/deployagram/deployagram-go/logger-client => ../../../LANGUAGES/go/deployagram-go/logger-client
)
