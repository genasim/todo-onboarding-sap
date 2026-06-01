package config

import (
	"fmt"
	"log"
	"os"
	"strconv"
)

type Config struct {
	Port       int
	DBHost     string
	DBUser     string
	DBPassword string
	DBName     string
}

func LoadEnvVars(portEnv string) *Config {
	var PORT = 3333
	if envPort, err := strconv.Atoi(getEnv(portEnv, "3333")); err != nil {
		fmt.Println("TODO_SERVER_PORT env variable present but could not convert to number")
	} else {
		PORT = envPort
	}

	dbUser := getEnv("POSTGRES_USER", "")
	dbPassword := getEnv("POSTGRES_PASSWORD", "")
	dbDatabaseName := getEnv("POSTGRES_DB", "")
	dbHost := getEnv("POSTGRES_HOST", "")

	if dbUser == "" || dbPassword == "" || dbDatabaseName == "" || dbHost == "" {
		log.Fatal("Cannot start todo server without database credentials")
	}

	cfg := &Config{
		Port:       PORT,
		DBHost:     dbHost,
		DBUser:     dbUser,
		DBPassword: dbPassword,
		DBName:     dbDatabaseName,
	}

	return cfg
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	fmt.Printf("Could not find env variable for %s key; defaulting to %s\n", key, defaultValue)
	return defaultValue
}
