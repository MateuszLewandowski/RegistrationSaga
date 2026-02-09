package main

import (
	"fmt"

	"github.com/mlewandowski/Registration/internal/config"
	"github.com/mlewandowski/Registration/internal/infra/database"
	"github.com/mlewandowski/Registration/internal/infra/messaging/email"
	"github.com/mlewandowski/Registration/internal/orchestrator"
	"go.uber.org/zap"
)

func main() {
	config := config.Load()

	var logger *zap.Logger
	var err error
	if config.Env == "Production" {
		logger, err = zap.NewProduction()
	} else {
		logger, err = zap.NewDevelopment()
	}

	if err != nil {
		panic(err)
	}

	db := database.NewPostgresConnection(config)
	emailSender := email.NewSmtpEmailSender(config)

	essa := orchestrator.NewSagaFactory().CreateFreeUserSaga(
		database.NewUserRepository(db, logger),
		emailSender,
		logger,
	)

	fmt.Println(essa.Steps)
}
