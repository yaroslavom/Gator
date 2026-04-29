package config

import (
	"encoding/json"
	"os"
)

type Config struct {
	DbURL           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

const configFileName = ".gatorconfig.json"

func Read() (Config, error) {
	var data Config

	filePath, err := getConfigFilePath()
	if err != nil {
		return data, err
	}

	configFile, err := os.ReadFile(filePath)
	if err != nil {
		return data, err
	}

	if err := json.Unmarshal(configFile, &data); err != nil {
		return data, err
	}

	return data, err
}

func (c *Config) SetUser(name string) error {
	oldName := c.CurrentUserName
	c.CurrentUserName = name

	err := write(c)
	if err != nil {
		c.CurrentUserName = oldName
		return err
	}
	return nil
}

func getConfigFilePath() (string, error) {
	var filePath string
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	filePath = homeDir + "/" + configFileName
	return filePath, nil
}

func write(cfg *Config) error {
	data, err := json.Marshal(cfg)
	if err != nil {
		return err
	}

	filePath, err := getConfigFilePath()
	if err != nil {
		return err
	}

	err = os.WriteFile(filePath, data, 0600)
	if err != nil {
		return err
	}
	return nil
}
