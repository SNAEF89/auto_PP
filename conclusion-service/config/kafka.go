package config

import "os"

type KafkaSettings struct {
	Broker  string
	Topic   string
	GroupID string
}

func LoadKafkaSettings() KafkaSettings {
	return KafkaSettings{
		Broker:  getKafkaEnv("KAFKA_BROKER", "127.0.0.1:9092"),
		Topic:   getKafkaEnv("KAFKA_TOPIC", "inspection.completed"),
		GroupID: getKafkaEnv("KAFKA_GROUP_ID", "conclusion-service"),
	}
}

func getKafkaEnv(name string, defaultValue string) string {
	value := os.Getenv(name)

	if value == "" {
		return defaultValue
	}

	return value
}
