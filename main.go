package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/kevenmiano/rinha2025/database"
	"github.com/kevenmiano/rinha2025/grain"
	"github.com/kevenmiano/rinha2025/service"
	"github.com/tochemey/goakt/v3/discovery/dnssd"

	goakt "github.com/tochemey/goakt/v3/actor"
	"github.com/tochemey/goakt/v3/remote"

	"github.com/tochemey/goakt/v3/log"
)

func main() {

	// use the address default log. real-life implement the log interface`
	logger := log.DebugLogger
	// get the configuration from the env vars
	config, err := service.GetConfig()
	//  handle the error
	if err != nil {
		logger.Fatal(err)
	}

	ctx := context.Background()

	// wait a bit for the database to be fully ready
	time.Sleep(2 * time.Second)

	stateStore := database.NewPostgresStore()

	// connect to the storage
	if err := stateStore.Start(ctx); err != nil {
		logger.Panic(err)
	}

	// define the discovery options
	discoConfig := dnssd.Config{
		DomainName: config.ServiceName,
	}
	// instantiate the dnssd discovery provider
	disco := dnssd.NewDiscovery(&discoConfig)

	// define the cluster configuration
	clusterConfig := goakt.
		NewClusterConfig().
		WithDiscovery(disco).
		WithPartitionCount(10).
		WithMinimumPeersQuorum(1).
		WithReplicaCount(1).
		WithDiscoveryPort(config.GossipPort).
		WithPeersPort(config.PeersPort).
		WithGrains(new(grain.PaymentGrain))

	// create the actor system
	actorSystem, err := goakt.NewActorSystem(
		config.ServiceName,
		goakt.WithLogger(logger),
		goakt.WithExtensions(stateStore),
		goakt.WithActorInitMaxRetries(3),
		goakt.WithRemote(remote.NewConfig(config.Host, config.RemotingPort)),
		goakt.WithCluster(clusterConfig))

	// start the actor system
	if err := actorSystem.Start(ctx); err != nil {
		logger.Panic(err)
	}

	remoting := goakt.NewRemoting()

	// wait for system to start properly
	time.Sleep(5 * time.Second)

	// create the account service
	paymentService := service.NewPaymentService(actorSystem, logger, config.Port)
	// start the account service
	logger.Info("Starting payment service...")
	paymentService.Start()
	logger.Info("Payment service started successfully")

	sigs := make(chan os.Signal, 1)
	done := make(chan struct{}, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)

	// wait for a shutdown signal, and then shutdown
	go func() {
		<-sigs

		remoting.Close()

		// stop the actor system
		if err := actorSystem.Stop(ctx); err != nil {
			logger.Fatal(err)
		}

		// close this after the system
		if err := stateStore.Stop(ctx); err != nil {
			logger.Fatalf("failed to stop the persistence store: %v", err)
		}

		// stop the account service
		newCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		if err := paymentService.Stop(newCtx); err != nil {
			logger.Fatal(err)
		}

		done <- struct{}{}
	}()
	<-done

}
