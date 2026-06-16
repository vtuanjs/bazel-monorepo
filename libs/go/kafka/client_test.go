package kafka

import (
	"testing"

	kgo "github.com/segmentio/kafka-go"
	"github.com/stretchr/testify/assert"
)

func TestToKafkaHeaders(t *testing.T) {
	t.Parallel()

	t.Run("return nil when no headers", func(t *testing.T) {
		assert.Nil(t, toKafkaHeaders(nil))
		assert.Nil(t, toKafkaHeaders(map[string]string{}))
	})

	t.Run("return kafka headers when headers present", func(t *testing.T) {
		got := toKafkaHeaders(map[string]string{"k": "v"})
		assert.Equal(t, []kgo.Header{{Key: "k", Value: []byte("v")}}, got)
	})
}

func TestFromKafka(t *testing.T) {
	t.Parallel()

	t.Run("map all fields and decode headers", func(t *testing.T) {
		in := kgo.Message{
			Topic:     "t",
			Partition: 2,
			Offset:    7,
			Key:       []byte("key"),
			Value:     []byte("val"),
			Headers:   []kgo.Header{{Key: "h", Value: []byte("hv")}},
		}
		got := fromKafka(in)
		assert.Equal(t, "t", got.Topic)
		assert.Equal(t, 2, got.Partition)
		assert.Equal(t, int64(7), got.Offset)
		assert.Equal(t, []byte("key"), got.Key)
		assert.Equal(t, []byte("val"), got.Value)
		assert.Equal(t, map[string]string{"h": "hv"}, got.Headers)
	})

	t.Run("leave headers nil when none present", func(t *testing.T) {
		got := fromKafka(kgo.Message{Topic: "t"})
		assert.Nil(t, got.Headers)
	})
}
