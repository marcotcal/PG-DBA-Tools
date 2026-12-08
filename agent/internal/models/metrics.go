/*******************************************************************************
   PGDBATOOLS AGENT

   START  : 2026-08-06
   AUTHOR : Marco Túlio Castro
********************************************************************************/

package models

type BaseModel interface {
	execute()
	getCommand()
}

type 