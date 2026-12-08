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
package loader

import (
	"errors"
	"log"
	"os"
)

type QueryDefinition struct {
	Name          string `yaml:"name"`
	Description   string `yaml:"description"`
	LatestVersion int    `yaml:"latest_version"`
	FileName      string `yaml:"file_name"`
	Query         string `yaml:"-"`
}

type CommandDefinition struct {
	Name            string `yaml:"name"`
	Description     string `yaml:"description"`
	FileName        string `yaml:"file_name"`
	CmdGroup        string `yaml:"cmd_group"`
	OperatingSystem string `yaml:"-"`
	Command         string `yaml:"-"`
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

func (qd *QueryDefinition) loadQueryFromFile(path string, pgVersion string, versions []string, name string) string {

	for _, version := range versions {

		if version > pgVersion {
			continue
		}

		queryPath := path + "/" + version + "/" + name

		_, err := os.Stat(queryPath)
		if err == nil {
			// file exists
			query, err := os.ReadFile(queryPath)
			if err != nil {
				log.Fatal(err)
			}
			return string(query)
		} else if errors.Is(err, os.ErrNotExist) {
			// file does not exists
			continue
		} else {
			// another error
			log.Fatal(err)
		}

	}
	return ""

}

func (cmd *CommandDefinition) loadCmdFromFile(path, cmdGroup string, name string) string {

	commandPath := path + "/" + cmdGroup + "/" + name

	_, err := os.Stat(commandPath)
	if err == nil {
		// file exists
		command, err := os.ReadFile(commandPath)
		if err != nil {
			log.Fatal(err)
		}
		return string(command)
	} else if errors.Is(err, os.ErrNotExist) {
		log.Fatal(err)
	} else {
		// another error
		log.Fatal(err)
	}

	return ""
}
