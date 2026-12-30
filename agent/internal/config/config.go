/*******************************************************************************
   PGDBATOOLS AGENT

   START  : 2026-08-06
   AUTHOR : Marco Túlio Castro
********************************************************************************/

package config

import (
	"errors"
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Agent     AgentConfig      `yaml:"agent"`
	Server    ServerConfig     `yaml:"server"`
	Instances []InstanceConfig `yaml:"instances"`
}

type AgentConfig struct {
	Name     string `yaml:"name"`
	Interval string `yaml:"interval"`
	LogLevel string `yaml:"log_level"`
	LogFile  string `yaml:"log_file"`
}

type APIKeyConfig struct {
	Name string `yaml:"name"`
	Key  string `yaml:"key"`
}

type ServerConfig struct {
	URL     string         `yaml:"url"`
	APIKeys []APIKeyConfig `yaml:"api_keys"`
}

type InstanceConfig struct {
	Name         string `yaml:"name"`
	Version      int    `yaml:"version"`
	MajorVersion string `yaml:"-"`
	Host         string `yaml:"host"`
	Port         int    `yaml:"port"`
	Database     string `yaml:"database"`
	User         string `yaml:"user"`
	Password     string `yaml:"password"`
	Active       bool   `yaml:"active"`
}

func Load(filename string) (*Config, error) {

	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	cfg := &Config{}

	err = yaml.Unmarshal(data, cfg)
	if err != nil {
		return nil, err
	}

	for index, db := range cfg.Instances {

		if !cfg.Instances[index].Active {
			continue
		}

		if db.Password == "" {
			pass := os.Getenv("PG_PASSWORD")
			if pass != "" {
				cfg.Instances[index].Password = pass
			}
		}

	}

	return cfg, nil
}

func (cfg *Config) Validate() error {

	if len(cfg.Instances) == 0 {
		return errors.New("no database instances configured")
	}

	for _, inst := range cfg.Instances {

		if !inst.Active {
			continue
		}

		if inst.Host == "" {
			return fmt.Errorf("instance '%s': host not informed", inst.Name)
		}

		if inst.Port == 0 {
			return fmt.Errorf("instance '%s': invalid port", inst.Name)
		}

	}

	return nil
}
