package db

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/bittukr20/go-gin-boilerplate/app/config"
	"github.com/bittukr20/go-gin-boilerplate/app/logger"

	"sync"

	"github.com/samber/lo"
	"go.uber.org/zap"
	"gorm.io/gorm"
	ormLoggger "gorm.io/gorm/logger"
)

var appDb *gorm.DB // singleton
var createAppDbOnce sync.Once

func getGormConfig() (dbConfig *gorm.Config) {
	dbConfig = &gorm.Config{
		TranslateError: true,
	}
	var dbLogLevel ormLoggger.LogLevel = lo.Switch[string, ormLoggger.LogLevel](config.GetConfig().DB_LOG_LEVEL).
		Case("info", ormLoggger.Info).
		Case("warn", ormLoggger.Warn).
		Case("error", ormLoggger.Error).
		Default(ormLoggger.Error)

	dbConfig.Logger = ormLoggger.New(log.New(os.Stdout, "\r\n", log.LstdFlags), ormLoggger.Config{
		SlowThreshold:             200 * time.Millisecond,
		LogLevel:                  dbLogLevel,
		IgnoreRecordNotFoundError: true,
		// Logs "$1, $2" instead of the real values, so slow or failed queries never leak user data
		ParameterizedQueries: true,
	})
	return
}

type DatabaseProvider func(dbUrl string, config *gorm.Config) *gorm.DB

var dbProviders map[string]DatabaseProvider = map[string]DatabaseProvider{}

func InjectDBProvider(name string, provider DatabaseProvider) {
	dbProviders[name] = provider
}

func init() {
	InjectDBProvider("postgres", ProvidePostgresDB)
}

func GetAppDB() *gorm.DB {

	createAppDbOnce.Do(func() {
		logger.Log.Warn("App: Initialising database")
		DBUrl := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s", config.GetConfig().DB_HOST, config.GetConfig().DB_USER, config.GetConfig().DB_PASSWORD, config.GetConfig().DB_NAME, config.GetConfig().DB_PORT)
		appDb = dbProviders["postgres"](DBUrl, getGormConfig())

		sqlDB, err := appDb.DB()
		if err != nil {
			logger.Log.Error("Error in Create App DB Instance", zap.Error(err))
		}

		// Set connection pool settings
		DB_MIN_CONNECTION := config.GetConfig().DB_MIN_CONNECTION
		if DB_MIN_CONNECTION <= 0 {
			DB_MIN_CONNECTION = 2 // Default value if environment variable is not set or invalid
		}

		DB_MAX_CONNECTION := config.GetConfig().DB_MAX_CONNECTION
		if DB_MAX_CONNECTION <= 0 {
			DB_MAX_CONNECTION = 40 // Default value if environment variable is not set or invalid
		}

		sqlDB.SetMaxIdleConns(DB_MIN_CONNECTION)
		sqlDB.SetMaxOpenConns(DB_MAX_CONNECTION)

		//UNCOMMENT BELOW LINE TO RUN MIGRATIONS
		// lo.Must0(appDb.AutoMigrate(&models.Album{}))
	})

	return appDb
}

// CloseAppDB closes the connection pool. Call it once, after the server has stopped.
func CloseAppDB() error {
	if appDb == nil {
		return nil
	}
	sqlDB, err := appDb.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
