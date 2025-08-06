package clickhouse

import (
    "gorm.io/driver/clickhouse"
    "gorm.io/gorm"
    "gorm.io/gorm/logger"
)

type Config struct {
    Dsn     string
    LogMode bool
}

func Initialize(config Config) (db *gorm.DB, err error) {
    //启动Gorm支持
    var logMode logger.LogLevel
    if config.LogMode {
        logMode = logger.Info
    } else {
        logMode = logger.Silent
    }
    return gorm.Open(clickhouse.Open(config.Dsn), &gorm.Config{
        Logger: logger.Default.LogMode(logMode),
    })
}
