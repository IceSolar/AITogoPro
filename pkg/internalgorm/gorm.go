package internalgorm

import (
	"fmt"
	"log"

	"go-tweets/internal/config"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DBMap 保存多个数据库连接，key = 数据库名（default, order, ...）
type DBMap map[string]*gorm.DB

// NewDBMap 根据 config.yaml 中的 mysql 配置初始化所有数据库连接
func NewDBMap(cfg *config.YamlConfig) (DBMap, error) {
	dbMap := make(DBMap)
	for name, dbCfg := range cfg.MySQL {
		dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=%s&parseTime=True&loc=Local",
			dbCfg.User, dbCfg.Password, dbCfg.Host, dbCfg.Port, dbCfg.Database, dbCfg.Charset)

		db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
			Logger: logger.Default.LogMode(logger.Info),
		})
		if err != nil {
			return nil, fmt.Errorf("gorm connect [%s] failed: %w", name, err)
		}
		dbMap[name] = db
		log.Printf("gorm [%s] connected: %s/%s", name, dbCfg.Host, dbCfg.Database)
	}
	return dbMap, nil
}
