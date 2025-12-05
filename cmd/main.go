package main

import (
	"fmt"
	"log"

	"github.com/neo4j/neo4j-go-driver/v5/neo4j"

	"git.hblab.vn/hblab/blockchain/base-api-go/config"
	"git.hblab.vn/hblab/blockchain/base-api-go/infra"
	"git.hblab.vn/hblab/blockchain/base-api-go/pkg/i18n"
)

//	@title			Swagger Example API
//	@version		1.0
//	@description	This is a sample server celler server.
//	@termsOfService	http://swagger.io/terms/

//	@host		localhost:8080
//	@BasePath	/api

// @securityDefinitions.apikey	Bearer
// @in							header
// @name						Authorization
func main() {
	fmt.Println("---- Hello world! ----")

	config.Setup()

	i18n.SetupI18n()

	dbClient := dbConnect()
	//defer dbClient.Close(context.Background())
	server := infra.SetupServer(dbClient)
	// Disable auto migration
	//infra.Migration(dbClient)

	server.Router.Run(":8080")
}

func dbConnect() neo4j.DriverWithContext {
	db, err := infra.Neo4jOpen()
	if err != nil {
		log.Fatal("[main] DB connect error: ", err)
	}
	return db
}
