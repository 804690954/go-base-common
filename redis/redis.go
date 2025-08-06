package redis

import redisPkg "github.com/zeromicro/go-zero/core/stores/redis"

type Config struct {
    Host string
    Pass string
    Type string
}

// Initialize redis 初始化
func Initialize(config Config) (redis *redisPkg.Redis) {
    return redisPkg.New(config.Host, func(r *redisPkg.Redis) {
        r.Type = config.Type
        r.Pass = config.Pass
    })
}
