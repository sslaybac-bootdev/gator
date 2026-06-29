package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Config struct {
	DBURL           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

func getConfigPath() (string, error) {
	path, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	full_path := filepath.Join(path, ".gatorconfig.json")
	return full_path, nil
}

func Read() (Config, error) {
	full_path, err := getConfigPath()
	if err != nil {
		return Config{}, err
	}

	f, err := os.Open(full_path)
	if err != nil {
		return Config{}, err
	}
	defer f.Close()

	decoder := json.NewDecoder(f)
	cfg := Config{}
	err = decoder.Decode(&cfg)

	return cfg, nil
}

func (c Config) SetUser(name string) error {
	c.CurrentUserName = name

	full_path, err := getConfigPath()
	if err != nil {
		fmt.Printf("%v\n", err)
		return err
	}

	f, err := os.Create(full_path)
	if err != nil {
		fmt.Printf("%v\n", err)
		return err
	}
	defer f.Close()

	encoder := json.NewEncoder(f)
	err = encoder.Encode(c)
	if err != nil {
		fmt.Printf("%v\n", err)
		return err
	}

	return nil
}
