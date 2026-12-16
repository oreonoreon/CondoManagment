package main

import (
	"awesomeProject/internal/config"
	"awesomeProject/internal/repo"
	"awesomeProject/internal/server"
	"awesomeProject/internal/services"
	"context"
	"database/sql"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"time"
)

func main() {
	conf := config.InitConfig()

	confEnv := config.LoadEnv()

	zapConfig := zap.NewProductionConfig()
	zapConfig.EncoderConfig.EncodeTime = zapcore.TimeEncoderOfLayout(time.RFC3339)
	if conf.DebugLogLevel {
		zapConfig.Level = zap.NewAtomicLevelAt(zap.DebugLevel)
	}
	zapConfig.OutputPaths = []string{conf.LogPath}
	logger, err := zapConfig.Build()

	defer zap.L().Sync()

	undo := zap.ReplaceGlobals(logger)
	defer undo()

	zap.L().Info("APPLICATION START")

	// Явно логируем реально применённые значения конфига окружения,
	// чтобы на проде (Railway) сразу было видно, что подхватилось из ENV.
	zap.L().Info("Environment config loaded",
		zap.Bool("IsProduction", confEnv.IsProduction),
		zap.String("FrontURL", confEnv.FrontURL),
	)
	if confEnv.SessionSecretGenerated {
		zap.L().Warn("SESSION_SECRET not set: using a random key, sessions will reset on restart")
	}

	//create Db connection
	db, err := repo.ConnectionPostgreSQl(confEnv)
	if err != nil {
		panic(err)
	}

	defer func(db *sql.DB) {
		err := db.Close()
		if err != nil {
			zap.L().Error("db.Close()", zap.Error(err))
		}
	}(db)

	//db
	postgre := repo.NewRepository(db)

	//services
	serviceReservationInfo := services.NewServiceReservationInfo(postgre)
	serviceReservation := services.NewService(postgre, postgre, postgre, *serviceReservationInfo)
	serviceSettings := services.NewServiceSettings(postgre)
	serviceCleaning := services.NewServiceCleaning(postgre)
	serviceCheckIn := services.NewServiceCheckIn(postgre, postgre, confEnv.Location)
	serviceStatus := services.NewServiceStatus(postgre, serviceCheckIn)

	serviceTransaction := services.NewTransactionalService(serviceReservation, serviceCleaning, serviceReservationInfo, serviceStatus, postgre)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	//writing in db the settings
	_, err = serviceSettings.Set(ctx, &conf)
	if err != nil {
		panic(err)
	}

	//services
	serviceExcel := services.NewServiceExcel(postgre, serviceReservation)
	serviceApartment := services.NewServiceApartment(postgre)
	serviceBnB := services.NewServiceBnB(postgre, postgre, postgre, postgre, postgre)
	servicesUsers := services.NewServiceUsers(postgre)
	serviceAccess := services.NewServiceAccess(postgre)
	serviceAdmin := services.NewServiceAdmin(postgre, servicesUsers)

	//handlers
	handler := server.NewHandle(
		serviceReservation,
		serviceTransaction,
		serviceSettings,
		serviceExcel,
		serviceApartment,
		serviceBnB,
		servicesUsers,
		serviceAccess,
		serviceAdmin,
		serviceCheckIn,
		confEnv,
	)

	//server
	server.Gin(handler)
}
