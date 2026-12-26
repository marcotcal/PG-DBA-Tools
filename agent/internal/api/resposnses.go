package api

type OperatingSystems struct {
	OSNames []string `json:"operating_system"`
}

type PostgreSQLVersions struct {
	Versions []string `json:"postgresql_version"`
}

type QueryInfo struct {
	Name              string `json:"name"`
	Description       string `json:"description"`
	PostgreSQLVersion string `json:"postgresql_version"`
}

type CommandInfo struct {
	Name            string `json:"name"`
	Description     string `json:"description"`
	OperatingSystem string `json:"operating_system"`
}

type MetricsNames struct {
	Queries  []QueryInfo   `json:"queries"`
	Commands []CommandInfo `json:"commands"`
}
