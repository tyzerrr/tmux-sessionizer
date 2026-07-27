package config

import (
	"fmt"
	"log/slog"
)

type Env interface {
	Get(key string) (string, error)
	Set(key, value string)
	Delete(key string)
}

type env struct {
	logger *slog.Logger
	values *map[string]string
}

func NewEnv(logger *slog.Logger, values *map[string]string) Env {
	if values == nil {
		initialized := make(map[string]string)
		values = &initialized
	} else if *values == nil {
		*values = make(map[string]string)
	}

	return &env{
		logger: logger,
		values: values,
	}
}

func (e *env) Get(key string) (string, error) {
	if _, ok := (*e.values)[key]; !ok {
		e.logger.Error("key not found", "key", key)
		return "", fmt.Errorf("key %s not found", key)
	}

	return (*e.values)[key], nil
}

func (e *env) Set(key, value string) {
	if _, ok := (*e.values)[key]; ok {
		e.logger.Error("key already exists, so update", "key", key)
	}

	(*e.values)[key] = value
}

func (e *env) Delete(key string) {
	if _, ok := (*e.values)[key]; !ok {
		e.logger.Error("key not found, so skip", "key", key)
		return
	}
	delete(*e.values, key)
}
