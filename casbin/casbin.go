package casbin

import (
    gormAdapter "github.com/casbin/gorm-adapter/v3"
)

type Config struct {
    DriverName     string
    DataSourceName string
}

func Initialize(config Config) (*gormAdapter.Adapter, error) {
    return gormAdapter.NewAdapter(config.DriverName, config.DataSourceName, true)
}
