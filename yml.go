package main

import (
	"gopkg.in/yaml.v3"
)

type Config struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description,omitempty"`
	Apps        []App  `yaml:"apps"`
}

type App struct {
	Name    string   `yaml:"name"`
	Command []string `yaml:"command"`
	Env     []string `yaml:"env,omitempty"`
	Cwd     string   `yaml:"cwd,omitempty"`
	Restart bool     `yaml:"restart,omitempty"`
	Enabled bool     `yaml:"enabled,omitempty"`
}

func ParseYAML(data []byte) Config {
	var apps Config

	err := yaml.Unmarshal(data, &apps)

	if err != nil {
		return Config{}
	}

	return apps
}
