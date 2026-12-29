package OutputAdapters

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"
)

type DatabaseManager struct {
	db *sql.DB
}

func NewDatabaseManager ()(*DatabaseManager,error){
	return &DatabaseManager{},nil
}

func (dm *DatabaseManager) GetDBConnection() *sql.DB {
	return dm.db
}

func openDB(driveName,dsn string) (*sql.DB,error){
	db,err := sql.Open(driveName,dsn)
	if err != nil {
		return nil,err
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil,err
	}
	return db,nil
}


func (dm *DatabaseManager) ConnectToDatabase() error{
	waitTime,err := intFromEnv("WaitTimeInSecondEnv",5)
	if err != nil {
		return err
	}
	repeatTime,err := intFromEnv("RepeatTime",5)
	if err != nil {
		return err
	}
	for i := 1;i <= repeatTime;i++{
		db,err := openDB(os.Getenv("DRIVER_NAME"),os.Getenv("DSN"))
		if err == nil {
			dm.db = db
			log.Printf("Database connected!!!")
			return nil
		}
		log.Printf("Can't connect to database (%d/%d): %v", i, repeatTime, err)
		time.Sleep(time.Duration(waitTime)*time.Second)
	}
	return ErrCanNotConnectToDB
}

func intFromEnv(name string,defaultValue int)(int,error){
	raw := os.Getenv(name)
	if raw == ""{
		return defaultValue,nil
	}
	value,err := strconv.Atoi(raw)
	if err != nil {
		return 0,fmt.Errorf("%s must be an integer :%w",name,err)
	}
	return value,nil
}