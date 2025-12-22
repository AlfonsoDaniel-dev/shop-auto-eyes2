package config

import (
	"errors"
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

var EnvVars map[string]string = make(map[string]string)

func LoadConfig() error {

	err := godotenv.Load(".env")

	EnvVars["APP_HOST"] = os.Getenv("APP_HOST")
	EnvVars["APP_PORT"] = os.Getenv("APP_PORT")
	EnvVars["DB_HOST"] = os.Getenv("DB_HOST")
	EnvVars["DB_PORT"] = os.Getenv("DB_PORT")
	EnvVars["DB_USER"] = os.Getenv("DB_USER")
	EnvVars["DB_PASSWORD"] = os.Getenv("DB_PASSWORD")
	EnvVars["DB_NAME"] = os.Getenv("DB_NAME")

	err = validateEnvVars()

	return err
}

func validateEnvVars() error {
	for k, variable := range EnvVars {
		if variable == "" {
			errStr := fmt.Sprintf("Environment variable %s is empty", k)
			return errors.New(errStr)
		}
	}
	return nil
}
