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
	"strings"

	"gopkg.in/yaml.v3"
)

func loadQueryFromFile(path string, pgVersion string, versions []string, name string) (string, error) {

	for _, version := range versions {

		if version > pgVersion {
			continue
		}

		queryPath := filepath.Join(path, version, name)

		query, err := os.ReadFile(queryPath)

		if err == nil {
			return string(query), nil
		}

		if os.IsNotExist(err) {
			continue
		}

		return "", err
	}

	return "", fmt.Errorf(
		"query file %s not found for PostgreSQL version %s",
		name, pgVersion,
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

	for _, cluster := range cfg.Instances {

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

				metrics.VersionsInPath = make([]string, len(versionDirs)-1)

				err = yaml.Unmarshal(data, &metrics)
				if err != nil {
					return err
				}

				for i, version := range versionDirs {
					if err != nil {
						log.Fatal(err)
					}
					if version.Name() == "definition.yaml" {
						continue
					}
					metrics.VersionsInPath[i-1] = version.Name()
				}

				metrics.Group = group
				metrics.GroupLevel = len(parts)
				metrics.Path = path
				metrics.PostgreSQLVersion = cluster.MajorVersion

				for index := range metrics.Queries {

					query, err := loadQueryFromFile(dirPath, cluster.MajorVersion,
						metrics.VersionsInPath, metrics.Queries[index].FileName)

					if err != nil {
						return err
					}

					metrics.Queries[index].Query = query

				}

				list = append(list, metrics)
			}

			return nil
		})

		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading directory: %v\n", err)
		}
	}

	// search for commands

	root = "commands"

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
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

			metrics.VersionsInPath = nil

			err = yaml.Unmarshal(data, &metrics)
			if err != nil {
				return err
			}

			metrics.OperatingSystem = OperatingSystem
			metrics.GroupLevel = 0
			metrics.Group = ""
			metrics.Path = path
			metrics.PostgreSQLVersion = ""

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
