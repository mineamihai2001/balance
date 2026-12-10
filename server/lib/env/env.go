package env

import (
	cenv "github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

// Schema contains all server environment variables.
type Schema struct {
	Port          string `env:"PORT" envDefault:"8080"`
	GinMode       string `env:"GIN_MODE" envDefault:"debug"`
	MongoURI      string `env:"MONGO_URI" envDefault:"mongodb://mongo:27017"`
	MongoDatabase string `env:"MONGO_DATABASE" envDefault:"balance"`
	MongoUser     string `env:"MONGO_USER"`
	MongoPassword string `env:"MONGO_PASSWORD"`
	JWTSecret     string `env:"JWT_SECRET" envDefault:"balance-dev-secret-change-in-prod"`
}

var Config = Parse()

// Parse reads environment variables into Config, optionally loading a local .env file.
func Parse() Schema {
	_ = godotenv.Load()

	cfg, err := cenv.ParseAs[Schema]()
	if err != nil {
		panic(err)
	}

	return cfg
}
