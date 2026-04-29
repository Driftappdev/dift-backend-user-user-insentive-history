package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/diftappdev/libpackage/adminshield"
	"github.com/gin-gonic/gin"

	"dift_userinfo_go/user-incentive-history-service/config"
	db "dift_userinfo_go/user-incentive-history-service/db/postgres"
	"dift_userinfo_go/user-incentive-history-service/handler"
	httpadapter "dift_userinfo_go/user-incentive-history-service/internal/adapter/http"
	kafkaAdapter "dift_userinfo_go/user-incentive-history-service/internal/adapter/kafka"
	repository "dift_userinfo_go/user-incentive-history-service/internal/adapter/repository"
	kafkaInfra "dift_userinfo_go/user-incentive-history-service/internal/integration/kafka"
	"dift_userinfo_go/user-incentive-history-service/internal/service"
	eventing "dift_userinfo_go/user-incentive-history-service/internal/servicecore/eventing"
)

func main() {
	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		configPath = "config/config.yaml"
	}

	httpPort := os.Getenv("HTTP_PORT")
	if httpPort == "" {
		httpPort = "8080"
	}

	cfg, err := config.Load(configPath)
	if err != nil {
		log.Fatal(err)
	}

	dbConn, err := db.NewPostgres(db.Config{DSN: cfg.Database.DSN})
	if err != nil {
		log.Fatal(err)
	}
	defer dbConn.Close()

	repo := repository.NewPostgresRepository(dbConn)
	svc := service.NewIncentiveService(repo)

	consumerAdapter := kafkaAdapter.NewIncentiveConsumer(svc)
	consumer := kafkaInfra.NewConsumer(cfg.Kafka.Brokers, cfg.Kafka.GroupID, cfg.Kafka.IncentiveTopic)
	reliableConsumer, err := eventing.NewReliableConsumer()
	if err != nil {
		log.Fatal(err)
	}
	defer consumer.Close()
	go consumer.Consume(reliableConsumer.Wrap(context.Background(), cfg.Kafka.IncentiveTopic, consumerAdapter.Handle))

	mw := httpadapter.NewMiddlewareSet("user-insentive-history")
	r := gin.Default()
	r.Use(
		httpadapter.Recover(mw),
		httpadapter.AccessLog(mw),
		httpadapter.RateLimit(mw),
	)
	incentiveHandler := handler.NewIncentiveHandler(svc)
	r.GET("/users/:user_id/incentives", incentiveHandler.GetUserIncentives)
	admin := r.Group("/api/v1/admin", adminshield.GinRequireRoles("SUPER_ADMIN", "ADMIN", "EDITOR", "VIEWER"))
	admin.GET("/user-incentives/:user_id", incentiveHandler.GetUserIncentives)
	admin.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "user-insentive-history", "admin": true})
	})
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})
	go func() {
		if err := r.Run(":" + httpPort); err != nil {
			log.Fatal(err)
		}
	}()

	log.Println("user-incentive-history-service started")
	waitForShutdown()
}

func waitForShutdown() {
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
}
