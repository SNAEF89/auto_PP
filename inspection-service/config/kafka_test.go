package config

import "testing"

func TestLoadKafkaSettings(t *testing.T) {
	t.Setenv("KAFKA_BROKER", "")
	t.Setenv("KAFKA_TOPIC", "")
	if got, want := LoadKafkaSettings(), (KafkaSettings{Broker: "127.0.0.1:9092", Topic: "inspection.completed"}); got != want {
		t.Fatalf("defaults: %+v, want %+v", got, want)
	}
	t.Setenv("KAFKA_BROKER", "kafka:19092")
	t.Setenv("KAFKA_TOPIC", "test.topic")
	if got, want := LoadKafkaSettings(), (KafkaSettings{Broker: "kafka:19092", Topic: "test.topic"}); got != want {
		t.Fatalf("custom: %+v, want %+v", got, want)
	}
}
