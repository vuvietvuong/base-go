package infra

import (
	"context"
	"fmt"
	"os"

	"github.com/neo4j/neo4j-go-driver/v5/neo4j"
)

func Neo4jOpen() (driver neo4j.DriverWithContext, err error) {
	user := os.Getenv("NEO4J_USER")
	password := os.Getenv("NEO4J_PASSWORD")
	port := os.Getenv("NEO4J_PORT_2")
	host := os.Getenv("NEO4J_HOST")
	uri := fmt.Sprintf("bolt://%s:%s", host, port)

	driver, err = neo4j.NewDriverWithContext(uri, neo4j.BasicAuth(user, password, ""))

	if err != nil {
		err = fmt.Errorf("[infra.Neo4jOpen] failed to open neo4j connection: %v", err)
		return
	}

	err = driver.VerifyConnectivity(context.Background())
	if err != nil {
		err = fmt.Errorf("[infra.Neo4jOpen] failed to verify neo4j connection: %v", err)
		return
	}
	fmt.Println("Neo4j connected")
	return
}
