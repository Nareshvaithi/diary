package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/Nareshvaithi/diary/internal/api/handler"
	"github.com/Nareshvaithi/diary/internal/api/router"
	configs "github.com/Nareshvaithi/diary/internal/config"
	"github.com/Nareshvaithi/diary/internal/repository"

	"github.com/spf13/cobra"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var configFile string
var Cfg configs.Config

// rootCmd = your single CLI entrypoint
var rootCmd = &cobra.Command{
	Use:   "server",
	Short: "Start the server application",
	RunE: func(cmd *cobra.Command, args []string) error {
		return runServer()
	},
}

func init() {
	rootCmd.Flags().StringVarP(&configFile, "config", "c", "", "path to application config file")
	_ = rootCmd.MarkFlagRequired("config") // make config mandatory
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		log.Fatal(err)
	}
}

func runServer() error {
	if configFile == "" {
		return fmt.Errorf("config file path must not be empty")
	}

	var err error
	Cfg, err := configs.NewConfig(&configFile)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	mongoClient, err := InitDB(Cfg.Uri)
	fmt.Printf("test uri :%s\n", Cfg.Uri)
	if err != nil {
		return fmt.Errorf("failed to init DB: %w", err)
	}
	repo := repository.NewRepository(mongoClient, Cfg.DBName)

	h := handler.NewHandlers(repo)

	r := router.NewRouter(h)
	engine := r.InitRouter()

	log.Println("Server running on http://localhost:5050")
	if err := engine.Run(":5050"); err != nil {
		return fmt.Errorf("server failed: %w", err)
	}

	return nil
}

func InitDB(uri string) (*mongo.Client, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to DB: %w", err)
	}

	if err := client.Ping(ctx, nil); err != nil {
		return nil, fmt.Errorf("failed to ping DB: %w", err)
	}

	return client, nil
}
