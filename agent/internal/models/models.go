/***************************************************************************
 *  PGDBATOOLS AGENT
 *
 *  START  : 2026-11-12
 *  AUTHOR : Marco Túlio Castro
 ***************************************************************************/
/***************************************************************************
 *                                                                         *
 *   This program is free software; you can redistribute it and/or modify  *
 *   it under the terms of the GNU General Public License as published by  *
 *   the Free Software Foundation; either version 3 of the License, or     *
 *   (at your option) any later version.                                   *
 *                                                                         *
 ***************************************************************************/
package models

type PrometheusDefinition struct {
	Enabled bool   `yaml:"enabled"`
	Name    string `yaml:"name"`
	Type    string `yaml:"type"`
	Unit    string `yaml:"unit"`
}

type ModelColumns struct {
	Name        string `yaml:"name"`
	DataType    string `yaml:"data_type"`
	Description string `yaml:"description"`
}

type Model struct {
	ModelType string         `yaml:"model_type"`
	Header    int            `yaml:"header"`
	Columns   []ModelColumns `yaml:"columns"`
}

type QueryDefinition struct {
	Name          string                `yaml:"name"`
	Description   string                `yaml:"description"`
	LatestVersion int                   `yaml:"latest_version"`
	FileName      string                `yaml:"file_name"`
	Query         string                `yaml:"-"`
	Model         Model                 `yaml:"model"`
	Prometheus    *PrometheusDefinition `yaml:"prometheus,omitempty"`
}

type CommandDefinition struct {
	Name            string                `yaml:"name"`
	Description     string                `yaml:"description"`
	FileName        string                `yaml:"file_name"`
	CmdGroup        string                `yaml:"cmd_group"`
	OperatingSystem string                `yaml:"-"`
	Command         string                `yaml:"-"`
	Model           Model                 `yaml:"model"`
	Prometheus      *PrometheusDefinition `yaml:"prometheus,omitempty"`
}

type Metrics struct {
	Queries           []QueryDefinition   `yaml:"queries"`
	Commands          []CommandDefinition `yaml:"commands"`
	Group             string              `yaml:"-"`
	GroupLevel        int                 `yaml:"-"`
	OperatingSystem   string              `yaml:"-"`
	Path              string              `yaml:"-"`
	VersionsInPath    []string            `yaml:"-"`
	PostgreSQLVersion string              `yaml:"-"`
}
