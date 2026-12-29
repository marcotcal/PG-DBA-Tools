/*
******************************************************************************

	PGDBATOOLS AGENT

	START  : 2026-08-06
	AUTHOR : Marco Túlio Castro

*******************************************************************************
*/
package loader

import (
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"pgdbagent/internal/config"
	"pgdbagent/internal/models"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

func loadQueryFromFile(path string, version int, name string) (string, error) {

	queryPath := filepath.Join(path, strconv.Itoa(version), name)

	query, err := os.ReadFile(queryPath)

	if err == nil {
		return string(query), nil
	}

	if os.IsNotExist(err) {
		return "", nil
	}

	return "", fmt.Errorf(
		"query file %s not found for PostgreSQL version %d",
		name, version,
	)
}

func loadCmdFromFile(path, cmdGroup, name string) (string, error) {

	commandPath := filepath.Join(path, cmdGroup, name)

	command, err := os.ReadFile(commandPath)
	if err != nil {
		return "", err
	}

	return string(command), nil
}

func Load(cfg *config.Config) (*[]models.Metrics, error) {

	// metrics for queries and commands
	list := []models.Metrics{}

	// searh for queries

	root := "queries"

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Verify if it is a flien and if the name is "definition.yaml"
		if !d.IsDir() && d.Name() == "definition.yaml" {

			var metrics models.Metrics

			parts := strings.Split(path, string(filepath.Separator))
			group := filepath.Base(filepath.Dir(path))
			dirPath := filepath.Dir(path)

			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}

			versionDirs, err := os.ReadDir(dirPath)
			if err != nil {
				log.Fatal(err)
			}

			sort.Slice(versionDirs, func(i, j int) bool {
				return versionDirs[i].Name() > versionDirs[j].Name()
			})

			err = yaml.Unmarshal(data, &metrics)
			if err != nil {
				return err
			}

			metrics.Group = group
			metrics.GroupLevel = len(parts)
			metrics.Path = path

			for index := range metrics.Queries {

				metrics.Queries[index].VersionsInPath = make([]int, 0)
				versions := make(map[int]struct{})

				var latestVersion int

				for _, instance := range cfg.Instances {

					version := instance.Version

					query_text, err := loadQueryFromFile(dirPath,
						version, metrics.Queries[index].FileName)

					if query_text != "" {

						if _, exists := versions[version]; !exists {
							versions[version] = struct{}{}
							metrics.Queries[index].VersionsInPath =
								append(metrics.Queries[index].VersionsInPath, version)
							if version > latestVersion {
								latestVersion = version
							}
						}

						metrics.Queries[index].LatestVersion = latestVersion

						query := models.Query{
							Version:   version,
							QueryText: query_text,
						}

						if err != nil {
							return err
						}

						metrics.Queries[index].Query = append(
							metrics.Queries[index].Query, query,
						)

					}

				}
			}

			list = append(list, metrics)
		}

		return nil
	})

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading directory: %v\n", err)
	}

	// search for commands

	root = "commands"

	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {

		if err != nil {
			return err
		}

		// verify if it is a file and if the name is "definition.yaml"
		if !d.IsDir() && d.Name() == "definition.yaml" {

			var metrics models.Metrics

			OperatingSystem := filepath.Base(filepath.Dir(path))
			dirPath := filepath.Dir(path)

			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}

			osDirs, err := os.ReadDir(dirPath)
			if err != nil {
				log.Fatal(err)
			}

			sort.Slice(osDirs, func(i, j int) bool {
				return osDirs[i].Name() > osDirs[j].Name()
			})

			err = yaml.Unmarshal(data, &metrics)
			if err != nil {
				return err
			}

			metrics.OperatingSystem = OperatingSystem
			metrics.GroupLevel = 0
			metrics.Group = ""
			metrics.Path = path

			for index := range metrics.Commands {

				command, err := loadCmdFromFile(
					dirPath, metrics.Commands[index].CmdGroup, metrics.Commands[index].FileName)

				if err != nil {
					return err
				}

				metrics.Commands[index].OperatingSystem = OperatingSystem
				metrics.Commands[index].Command = command

			}

			list = append(list, metrics)
		}

		return nil
	})

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading directory: %v\n", err)
	}

	return &list, nil
}
