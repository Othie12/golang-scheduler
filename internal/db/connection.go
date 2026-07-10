package db

import (
	"log"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var RemoteDB *gorm.DB
var LocalSQLiteDB *gorm.DB

func init() {
	// if err := connect(); err != nil {
	// 	panic("Failed to connect to remote oracle database: " + err.Error())
	// }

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
	RemoteDB = conn
	log.Println("Remote oracle connected")
	return nil
}

// connect to oracle db that has the messages to send
// func connect() error {
// 	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
// 		config.DBConfig.Username, config.DBConfig.Password, config.DBConfig.Host,
// 		config.DBConfig.Port, config.DBConfig.Name)

// 	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})

// 	if err != nil {
// 		return err
// 	}
// 	RemoteDB = db
// 	return nil
// }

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
	VC_WBNO_DT string `gorm:"column:VC_WBNO_DT;type:VARCHAR(20)"`
	VC_CONTACT string `gorm:"column:VC_CONTACT;type:VARCHAR(20)"`
	VC_MESSAGE string `gorm:"column:VC_MESSAGE;type:VARCHAR(200)"`
	NU_FLAG    string `gorm:"column:NU_FLAG;type:INT DEFAULT 0"`
}

func (DT_TEMP_TEXTMSG) TableName() string {
	return "DT_TEMP_TEXTMSG"
}

func migrate() error {
	err := RemoteDB.AutoMigrate(
		&DT_TEMP_TEXTMSG{},
	)

	if err != nil {
		return err
	}

	return LocalSQLiteDB.AutoMigrate(
		&SentMSGResult{},
	)
}
