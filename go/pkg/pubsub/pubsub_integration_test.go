//go:build integration

package pubsub

import (
	"context"
	"os"
	"testing"
	"time"

	"cloud.google.com/go/pubsub"
	"github.com/stretchr/testify/require"
)

const (
	testServiceName    = "abema-backend-pkg-service"
	testProjectID      = "test-project-pkg"
	testTopicID        = "test-pubsub-topic-pkg"
	testSubscriptionID = "test-pubsub-subscription-pkg"
)

func TestMain(m *testing.M) {
	testMain(m)
}

func testMain(m *testing.M) int {
	os.Setenv("PUBSUB_EMULATOR_HOST", "localhost:9000")
	client, err := NewClient(context.Background(), testProjectID)
	if err != nil {
		panic(err)
	}
	defer client.Close()

	if exists, _ := client.Topic(testTopicID).Exists(context.Background()); !exists {
		topic, err := client.CreateTopic(context.Background(), testTopicID)
		if err != nil {
			panic(err)
		}
		if exists, _ := client.Subscription(testSubscriptionID).Exists(context.Background()); !exists {
			_, err = client.CreateSubscription(context.Background(), testSubscriptionID, pubsub.SubscriptionConfig{
				Topic:       topic,
				AckDeadline: 10 * time.Second,
			})
			if err != nil {
				panic(err)
			}
		}
	}
	return m.Run()
}

func TestNewClient(t *testing.T) { //nolint:paralleltest
	client, err := NewClient(context.Background(), testProjectID)
	require.NoError(t, err)
	require.NotNil(t, client)
	client.Close()
}
