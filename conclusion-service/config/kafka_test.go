package config

import "testing"

func TestLoadKafkaSettings(t *testing.T) {
	t.Setenv("KAFKA_BROKER", "")
	t.Setenv("KAFKA_TOPIC", "")
	t.Setenv("KAFKA_GROUP_ID", "")
	if got, want := LoadKafkaSettings(), (KafkaSettings{Broker: "127.0.0.1:9092", Topic: "inspection.completed", GroupID: "conclusion-service"}); got != want {
		t.Fatalf("defaults: %+v, want %+v", got, want)
	}
	t.Setenv("KAFKA_BROKER", "kafka:19092")
	t.Setenv("KAFKA_TOPIC", "test.topic")
	t.Setenv("KAFKA_GROUP_ID", "test-group")
	if got, want := LoadKafkaSettings(), (KafkaSettings{Broker: "kafka:19092", Topic: "test.topic", GroupID: "test-group"}); got != want {
		t.Fatalf("custom: %+v, want %+v", got, want)
	}
}
