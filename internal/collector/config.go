package collector

import (
	"os"
	"encoding/json"
)

type Config struct {
	IntervalSeconds int `json:"interval_seconds"`
	OutputFile string   `json:"output_file"`
	Host string         `json:"host"`
}

func LoadConfig(path string) (Config, error){
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}

	var config Config

	err = json.Unmarshal(data, &config)
	if err != nil {
		return Config{}, err
	}

	return config, nil
}