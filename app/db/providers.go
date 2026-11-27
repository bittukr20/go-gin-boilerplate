package db

import (
	"fmt"
	"time"

	"github.com/bittukr20/go-gin-boilerplate/app/logger"

	"github.com/samber/lo"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var (
	_numAttempts = 10
	_delay       = 1 * time.Second
	_openSync    = lo.Synchronize()
)

func attemptToOpen[T any](opener func() (*T, error)) *T {
	var t *T
	_, _, e := lo.AttemptWithDelay(_numAttempts, _delay, func(i int, d time.Duration) (err error) {
		logger.Log.Info("Opening attempt " + fmt.Sprint(i))
		_openSync.Do(func() {
			t, err = opener()
		})
		return
	})
	if t == nil {
		logger.Log.Panic(e.Error())
	}
	return t
}

func ProvidePostgresDB(dbUrl string, config *gorm.Config) *gorm.DB {
	logger.Log.Warn("App: Using postgres db")
	return attemptToOpen(func() (*gorm.DB, error) {
		return gorm.Open(postgres.Open(dbUrl), config)
	})
}
