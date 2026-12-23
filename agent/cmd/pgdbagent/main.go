/***************************************************************************
 *  PGDBATOOLS AGENT
 *
 *  START  : 2026-08-06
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

package main

import (
	"context"
	"flag"
	"log"
	"pgdbagent/internal/api"
	"pgdbagent/internal/config"
	"pgdbagent/internal/db"
	"pgdbagent/internal/loader"
)

func main() {

	ctx := context.Background()
	configPath := flag.String("config", "config.yaml", "Configuration File")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatal(err)
	}
	if err := cfg.Validate(); err != nil {
		log.Fatal(err)
	}
	if cfg != nil {
		_ = db.Connect(ctx, cfg)
	}

	metrics, err := loader.Load(cfg)
	if err != nil {
		log.Fatal(err)
	}

	apiServer := api.NewServer(
		"127.0.0.1",
		19287,
		metrics,
	)

	if err := apiServer.Start(); err != nil {
		log.Fatal(err)
	}

	/*
		for _, metric := range *metrics {

			if len(metric.Queries) > 0 {
				fmt.Println("Group: ", metric.Group, " Cluster Version:", metric.PostgreSQLVersion)
				for _, query := range metric.Queries {
					fmt.Println("   Query Name: ", query.Name)
					//fmt.Println(query.Query)
				}
			}

			if len(metric.Commands) > 0 {
				fmt.Println("Operating System:", metric.OperatingSystem)
				for _, command := range metric.Commands {
					fmt.Println("   Command Group: ", command.CmdGroup, "Command Name: ", command.Name)
					//fmt.Println(query.Query)
				}
			}

		}
	*/
}
