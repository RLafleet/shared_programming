package config

import (
	"encoding/json"
	"os"
)

func LoadConfigFromFile(filePath string) error {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, &Config)
}