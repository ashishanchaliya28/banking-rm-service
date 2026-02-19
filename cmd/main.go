package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"
	"github.com/banking-superapp/rm-service/config"
	"github.com/banking-superapp/rm-service/handler"
	"github.com/banking-superapp/rm-service/repository"
	"github.com/banking-superapp/rm-service/service"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"
)

func main() {
	cfg := config.Load()
	mongoClient, err := repository.NewMongoClient(cfg.MongoAtlasURI)
	if err != nil {
		log.Fatalf("MongoDB connection failed: %v", err)
	}
	defer mongoClient.Disconnect(context.Background())

	db := mongoClient.Database("banking_rm")
	if err := repository.CreateIndexes(db); err != nil {
		log.Fatalf("Failed to create indexes: %v", err)
	}

	rmRepo := repository.NewRMProfileRepo(db)
	aptRepo := repository.NewAppointmentRepo(db)
	interRepo := repository.NewInteractionRepo(db)
	rmSvc := service.NewRMService(rmRepo, aptRepo, interRepo)
	rmHandler := handler.NewRMHandler(rmSvc)

	app := fiber.New(fiber.Config{AppName: cfg.ServiceName, ReadTimeout: 30 * time.Second, WriteTimeout: 30 * time.Second})
	app.Use(recover.New())
	app.Use(requestid.New())
	app.Use(logger.New())

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok", "service": cfg.ServiceName})
	})

	v1 := app.Group("/v1")
	rm := v1.Group("/rm")
	rm.Get("/profile", rmHandler.GetProfile)
	rm.Post("/call/initiate", rmHandler.InitiateCall)
	rm.Post("/whatsapp", rmHandler.SendWhatsApp)
	rm.Post("/appointment", rmHandler.BookAppointment)
	rm.Get("/appointments", rmHandler.GetAppointments)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		log.Printf("Starting %s on port %s", cfg.ServiceName, cfg.Port)
		if err := app.Listen(":" + cfg.Port); err != nil {
			log.Fatalf("Server error: %v", err)
		}
	}()
	<-quit
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = app.ShutdownWithContext(ctx)
}
