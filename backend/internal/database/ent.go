package database

import (
	"fmt"
	"log"
	"sync"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/lizhiwei/summary/ent"
)

var (
	entClient     *ent.Client
	entClientOnce sync.Once
)

// GetEntClient 获取Ent客户端（单例）
func GetEntClient() (*ent.Client, error) {
	var err error
	entClientOnce.Do(func() {
		if DB == nil {
			err = fmt.Errorf("database not initialized, call database.Init() first")
			return
		}

		// 使用已有的sql.DB创建Ent客户端
		drv := entsql.OpenDB(dialect.MySQL, DB)
		entClient = ent.NewClient(ent.Driver(drv))
		log.Println("Ent client initialized")
	})

	if err != nil {
		return nil, err
	}

	return entClient, nil
}

// CloseEnt 关闭Ent客户端
func CloseEnt() error {
	if entClient != nil {
		return entClient.Close()
	}
	return nil
}
