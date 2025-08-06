package lindorm

import (
    "database/sql"
)

type Config struct {
    DataSource string
    Username   string
    Password   string
    Database   string
}

type Client struct {
    pool *ConnPool
}

type exec interface {
    Exec(f func(db Db) (interface{}, error)) (interface{}, error)
}

func Initialize(config Config) (*Client, error) {
    connInfo := &ConnInfo{
        url:      config.DataSource,
        user:     config.Username, // 数据库用户名
        password: config.Password, // 数据库密码
        database: config.Database, // 初始化连接指定的默认database
    }

    cp := OpenConnPool(connInfo, 100) //======= 100个连接的pool
    err := cp.OpenProbe(nil)          //探活
    if err != nil {
        return nil, err
    }
    err = healthCheck(cp) //健康检查
    if err != nil {
        return nil, err
    }
    return &Client{cp}, nil
}

func healthCheck(cp *ConnPool) error {
    db, err := cp.GetConn() // 注意这里只是给一个示例，生产环境下异常要cover
    if err != nil {
        return err
    }
    defer cp.ReleaseConn(db)

    stmt, err := db.Prepare(cp.sql)
    if err != nil {
        return err
    }
    defer stmt.Close()
    _, err = stmt.Exec()
    if err != nil {
        return err
    }
    return nil
}

type Db interface {
    QueryRow(query string, args ...interface{}) *sql.Row
    Query(query string, args ...interface{}) (*sql.Rows, error)
    Exec(query string, args ...interface{}) (sql.Result, error)
}

func (c *Client) Exec(f func(db Db) (interface{}, error)) (interface{}, error) {
    conn, err := c.pool.GetConn()
    if err != nil {
        return nil, err
    }
    defer c.pool.ReleaseConn(conn)
    return f(conn)
}
