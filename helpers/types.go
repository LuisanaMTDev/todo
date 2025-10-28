package helpers

import "github.com/LuisanaMTDev/todo/database/gosql_queries"

type ServerConfig struct {
	DbConnection *gosql_queries.Queries
	Platform     string
}
