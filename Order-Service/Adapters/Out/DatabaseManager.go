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

func NewDatabaseManager() (*DatabaseManager, error) {
	return &DatabaseManager{}, nil
}

func (dm *DatabaseManager) GetDBConnection() *sql.DB {
	return dm.db
}

func openDB(driver_name string, dsn string) (*sql.DB, error) {
	db, err := sql.Open(driver_name, dsn)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func (dm *DatabaseManager) ConnectToDatabase() error {
	dsn := os.Getenv("DSN")
	driver_name := os.Getenv("DRIVER_NAME")

	waitTimeInSecondEnv := os.Getenv("WaitTimeInSecondEnv")
	if waitTimeInSecondEnv == "" {
		waitTimeInSecondEnv = "5"
	}
	waitTime, err := strconv.Atoi(waitTimeInSecondEnv)
	if err != nil {
		return fmt.Errorf("WaitTimeInSecondEnv must be an integer: %w", err)
	}

	repeatTimeEnv := os.Getenv("RepeatTime")
	if repeatTimeEnv == "" {
		repeatTimeEnv = "10"
	}
	repeatTime, err := strconv.Atoi(repeatTimeEnv)
	if err != nil {
		return fmt.Errorf("RepeatTime must be an integer: %w", err)
	}

	for ; repeatTime > 0; repeatTime-- {
		db, err := openDB(driver_name, dsn)
		if err == nil {
			dm.db = db
			log.Println("Database connected!!!")
			return nil
		}
		log.Println("Can't connect to database, because of:")
		log.Println(err.Error())
		log.Printf("Retry after %d seconds", waitTime)
		time.Sleep(time.Duration(waitTime) * time.Second)
	}
	return ErrCanNotConnectToDB
}
