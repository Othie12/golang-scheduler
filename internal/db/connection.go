package db

import (
	"fmt"
	"log"
	"time"

	oracle "github.com/godoes/gorm-oracle"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"scoul.com/scoul-scheduler/config"
)

var RemoteDB *gorm.DB
var LocalSQLiteDB *gorm.DB

func init() {
	if err := connect(); err != nil {
		panic("Failed to connect to remote oracle database: " + err.Error())
	}

	if err := connectToLocal(); err != nil {
		log.Fatal("failed to connect to local sqlite database:", err)
	}

	if err := migrate(); err != nil {
		panic("Failed to run migration: " + err.Error())
	}
}

func connectToLocal() error {
	conn, err := gorm.Open(sqlite.Open("scoul-sms-scheduler.db"), &gorm.Config{})
	if err != nil {
		return err
	}

	LocalSQLiteDB = conn
	log.Println("SQLite connected")
	return nil
}

// connect to oracle db that has the messages to send
func connect() error {
	// dsn := "oracle://sms_user:secret123@192.168.1.20:1521/ORCLPDB1"
	dsn := fmt.Sprintf("oracle://%s:%s@%s:%s/%s",
		config.DBConfig.Username, config.DBConfig.Password, config.DBConfig.Host,
		config.DBConfig.Port, config.DBConfig.Name)

	db, err := gorm.Open(oracle.Open(dsn), &gorm.Config{})

	if err != nil {
		return err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return err
	}

	sqlDB.SetMaxOpenConns(10)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(time.Hour)

	if err := sqlDB.Ping(); err != nil {
		return err
	}

	log.Println("Connected to Oracle")

	RemoteDB = db
	return nil
}

type SentMSGResult struct {
	StatusCode        int
	StatusCodeMeaning string
	Number            string
	Status            string
	Cost              string
	MessageId         string
}

// only for development, production will use a procedure
type DT_TEMP_TEXTMSG struct {
	VC_WBNO_DT string `gorm:"column:VC_WBNO_DT"`
	VC_CONTACT string `gorm:"column:VC_CONTACT"`
	VC_MESSAGE string `gorm:"column:VC_MESSAGE"`
	NU_FLAG    string `gorm:"column:NU_FLAG"`
}

func (DT_TEMP_TEXTMSG) TableName() string {
	return "DT_TEMP_TEXTMSG"
}

func migrate() error {
	return LocalSQLiteDB.AutoMigrate(
		&SentMSGResult{},
	)
}
