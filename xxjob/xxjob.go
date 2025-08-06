package xxjob

import (
    "fmt"
    "github.com/xxl-job/xxl-job-executor-go"
)

const DEFAULTIP = "0.0.0.0"

type Config struct {
    ServerAddr   string
    ExecutorIp   string
    ExecutorPort string
    RegistryKey  string
}

func Initialize(config Config) *xxl.Executor {
    // 默认本地环境不启动xxjob
    if config.ExecutorIp == DEFAULTIP {
        return nil
    }
    exec := xxl.NewExecutor(
        xxl.ServerAddr(config.ServerAddr),
        xxl.AccessToken(""),                   //请求令牌(默认为空)
        xxl.ExecutorIp(config.ExecutorIp),     //可自动获取
        xxl.ExecutorPort(config.ExecutorPort), //默认9999（非必填）
        xxl.RegistryKey(config.RegistryKey),   //执行器名称
        xxl.SetLogger(&logger{}),              //自定义日志
    )
    exec.Init()
    return &exec
}

//xxl.Logger接口实现
type logger struct{}

func (l *logger) Info(format string, a ...interface{}) {
    fmt.Sprintf("xxjob log - "+format, a...)
}

func (l *logger) Error(format string, a ...interface{}) {
    fmt.Sprintf("xxjob log - "+format, a...)
}
