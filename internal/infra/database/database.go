package database

import (
	_ "github.com/go-sql-driver/mysql"
	config "github.com/gvillela7/fretefacil/configs"
	"github.com/gvillela7/fretefacil/internal/util"
	_ "github.com/joho/godotenv/autoload"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func NewDatabase() (*gorm.DB, error) {
	cfgDB := config.GetDBMysql()

	// Opening a driver typically will not attempt to connect to the database.
	dsn := cfgDB.User + ":" + cfgDB.Password + cfgDB.Tcp + cfgDB.Database + "?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		util.Log(true, false, "error", "failed to initialize database variables:", nil)
		return nil, err
	}
	return db, nil
}
