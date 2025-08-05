package config

import (
	"errors"
	"github.com/spf13/viper"
)

var cfg *config

type config struct {
	API              APIConfig
	DBMysql          DBConfig
	DBRedis          RedisConfig
	FreteFacilConfig FreteFacilConfig
}

type APIConfig struct {
	Port            string
	Environment     string
	Host            string
	Origins         string
	SessionLifetime int64
}

type DBConfig struct {
	URI        string
	Driver     string
	Tcp        string
	User       string
	Password   string
	Database   string
	ReplicaSet string
}

type RedisConfig struct {
	Host     string
	Port     uint16
	Password string
	DB       int
}

type FreteFacilConfig struct {
	RegisteredNumber string
	Token            string
	PlatformCode     string
}

func init() {
	//Service
	viper.SetDefault("api.port", "8000")
	viper.SetDefault("api.environment", "dev")
	viper.SetDefault("api.host", "localhost")
	viper.SetDefault("api.origins", "*")
	viper.SetDefault("api.session_lifetime", 1440)

	//MYSQL
	viper.SetDefault("mysql.driver", "mysql")
	viper.SetDefault("mysql.user", "")
	viper.SetDefault("mysql.password", "")
	viper.SetDefault("mysql.database", "")
	viper.SetDefault("mysql.migrations", "")
	viper.SetDefault("mysql.tcp", "")

	//DBRedis
	viper.SetDefault("redis.host1", "localhost")
	viper.SetDefault("redis.port", 6379)
	viper.SetDefault("redis.password", "")
	viper.SetDefault("redis.database", 0)

	//FreteFacil
	viper.SetDefault("fretefacil.registered_number", "")
	viper.SetDefault("fretefacil.token", "")
	viper.SetDefault("fretefacil.platform_code", "")
}

func Load(viperPath ...string) error {
	if len(viperPath) > 0 {
		viper.AddConfigPath(viperPath[0])
	} else {
		viper.AddConfigPath(".")
	}

	viper.SetConfigName("config")
	viper.SetConfigType("toml")
	err := viper.ReadInConfig()
	if err != nil {
		var configFileNotFoundError viper.ConfigFileNotFoundError
		if !errors.As(err, &configFileNotFoundError) {
			return err
		}
	}

	cfg = new(config)

	cfg.API = APIConfig{
		Port:            viper.GetString("api.port"),
		Environment:     viper.GetString("api.environment"),
		Host:            viper.GetString("api.host"),
		Origins:         viper.GetString("api.origins"),
		SessionLifetime: viper.GetInt64("api.session_lifetime"),
	}

	cfg.DBMysql = DBConfig{
		Driver:   viper.GetString("mysql.driver"),
		User:     viper.GetString("mysql.user"),
		Password: viper.GetString("mysql.password"),
		Database: viper.GetString("mysql.database"),
		Tcp:      viper.GetString("mysql.tcp"),
	}

	cfg.DBRedis = RedisConfig{
		Host:     viper.GetString("redis.host1"),
		Port:     viper.GetUint16("redis.port"),
		Password: viper.GetString("redis.password"),
		DB:       viper.GetInt("redis.database"),
	}

	cfg.FreteFacilConfig = FreteFacilConfig{
		RegisteredNumber: viper.GetString("fretefacil.registered_number"),
		Token:            viper.GetString("fretefacil.token"),
		PlatformCode:     viper.GetString("fretefacil.platform_code"),
	}

	return nil
}

func GetAPIConfig() APIConfig {
	return cfg.API
}

func GetDBMysql() DBConfig {
	return cfg.DBMysql
}

func GetDBRedis() RedisConfig {
	return cfg.DBRedis
}

func GetFreteFacilConfig() FreteFacilConfig {
	return cfg.FreteFacilConfig
}
