package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Config struct {
	DB_URL            string  `json:"db_url"`
	Current_user_name string `json:"current_user_name"`
}

const configFileName = ".gatorconfig.json"

func Read() (Config, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Config{}, err
	}
	configFileURL := filepath.Join(home, configFileName)

	data, err := os.ReadFile(configFileURL)
	if err != nil {
		return Config{}, err
	}
	var cfg Config
	err = json.Unmarshal(data, &cfg)
	if err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c *Config) SetUser(user_name string) {
	c.Current_user_name = user_name
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Println("failed to find Home DIR")
	}
	configFileURL := filepath.Join(home, configFileName)
	data, err := json.Marshal(c)
	if err != nil {
		fmt.Printf("Marshalling error: %s", err)
	}
	err = os.WriteFile(configFileURL, data, 0644)
	if err != nil {
		fmt.Println("Failed to write to .gatorconfig.json")
	}

}
