package config

import (
	"encoding/json"
	"os"
)

type Config struct {
	Host      string   `json:"host"`
	Hostname  string   `json:"hostname"`
	Port      int      `json:"port"`
	SecretKey string   `json:"secret_key"`
	Interval  int      `json:"interval"`
	Services  []string `json:"services"`
	// TODO: Add database connection details and other necessary configurations.
}

func GetConfig(path string) (*Config, error) {
	config := &Config{}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	err = json.Unmarshal(data, config)
	if err != nil {
		return nil, err
	}
	return config, nil
}
