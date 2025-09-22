// cmd/replication-agent/main.go
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/Sayeed-H/quicsync/pkg/config"
	"github.com/Sayeed-H/quicsync/pkg/messaging"
	"github.com/Sayeed-H/quicsync/pkg/transport"
)

var (
	cfgFile string
	logger  = logrus.New()
)

var rootCmd = &cobra.Command{
	Use:   "quicsync-agent",
	Short: "QuicSync Replication Agent",
	Long:  "High-performance cross-region database replication using QUIC and NATS",
	Run:   runAgent,
}

func init() {
	cobra.OnInitialize(initConfig)
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is ./config.yaml)")
	rootCmd.PersistentFlags().String("region", "us-east-1", "Region identifier")
	rootCmd.PersistentFlags().String("node-id", "", "Unique node identifier")
	rootCmd.PersistentFlags().String("log-level", "info", "Log level (debug, info, warn, error)")

	viper.BindPFlag("region", rootCmd.PersistentFlags().Lookup("region"))
	viper.BindPFlag("node_id", rootCmd.PersistentFlags().Lookup("node-id"))
	viper.BindPFlag("log_level", rootCmd.PersistentFlags().Lookup("log-level"))
}

func initConfig() {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		viper.SetConfigName("config")
		viper.SetConfigType("yaml")
		viper.AddConfigPath(".")
		viper.AddConfigPath("./config")
	}

	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		logger.Warnf("Config file not found: %v", err)
	}

	// Set log level
	level, err := logrus.ParseLevel(viper.GetString("log_level"))
	if err != nil {
		level = logrus.InfoLevel
	}
	logger.SetLevel(level)
}

func runAgent(cmd *cobra.Command, args []string) {
	var cfg config.Config
	if err := viper.Unmarshal(&cfg); err != nil {
		logger.Fatalf("Failed to unmarshal config: %v", err)
	}

	// Set defaults if not provided
	if cfg.Region == "" {
		cfg.Region = viper.GetString("region")
	}
	if cfg.NodeID == "" {
		cfg.NodeID = viper.GetString("node_id")
	}

	logger.Infof("Starting QuicSync agent for region: %s, node: %s", cfg.Region, cfg.NodeID)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Initialize NATS client
	natsClient, err := messaging.NewNATSClient(cfg.NATS, cfg.Region, logger)
	if err != nil {
		logger.Fatalf("Failed to create NATS client: %v", err)
	}
	defer natsClient.Close()

	// Initialize QUIC server
	quicServer, err := transport.NewQUICServer(cfg.QUIC, logger)
	if err != nil {
		logger.Fatalf("Failed to create QUIC server: %v", err)
	}
	defer quicServer.Close()

	// Register QUIC handlers
	quicServer.RegisterHandler("replication_batch", transport.HandleReplicationBatch(logger, func(batch types.ReplicationBatch) {
		logger.Infof("Received replication batch: %s with %d changes", batch.BatchID, len(batch.Changes))
		// TODO: Process the batch
	}))

	// Start QUIC server
	go func() {
		if err := quicServer.Start(ctx); err != nil {
			logger.Errorf("QUIC server error: %v", err)
		}
	}()

	// Subscribe to NATS events
	if err := natsClient.SubscribeToBatches(func(batch types.ReplicationBatch) {
		logger.Infof("Received batch via NATS: %s", batch.BatchID)
		// TODO: Process the batch or forward via QUIC
	}); err != nil {
		logger.Fatalf("Failed to subscribe to batches: %v", err)
	}

	// Wait for shutdown signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	logger.Info("QuicSync agent is running. Press Ctrl+C to exit.")
	<-sigChan
	logger.Info("Shutting down...")
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		logger.Fatal(err)
	}
}