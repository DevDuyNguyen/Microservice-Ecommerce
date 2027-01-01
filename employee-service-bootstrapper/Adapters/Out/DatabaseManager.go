package OutputAdapters

import (
	"database/sql"
	"log"
	"os"
	"strconv"
	"time"
)

type DatabaseManager struct {
	db *sql.DB
}

func NewDatabaseManager() (*DatabaseManager, error){
	return &DatabaseManager{}, nil
}

func (dm *DatabaseManager) GetDBConnection() (*sql.DB){
	return dm.db
}

func openDB(driver_name string, dsn string) (*sql.DB, error) {
	db, err:=sql.Open(driver_name, dsn)
	if err!=nil{
		return nil, err
	}
	if err:=db.Ping(); err!=nil{
		return nil, err
	}
	return db, nil
}
func (dm *DatabaseManager) ConnectToDatabase() (error){
	// dsn:="host=localhost port=5432 user=postgres password=111 dbname=duy1 sslmode=disable connect_timeout=5"
	dsn:=os.Getenv("DSN")
	driver_name:=os.Getenv("DRIVER_NAME")
	
	waitTimeInSecondEnv:=os.Getenv("WaitTimeInSecondEnv")
	repeatTimeEnv:=os.Getenv("RepeatTime")
	if waitTimeInSecondEnv==""{
		waitTimeInSecondEnv="5"
	}
	waitTime, err:=strconv.Atoi(waitTimeInSecondEnv)
	if err!=nil{
		return nil
	}

	if repeatTimeEnv==""{
		repeatTimeEnv="10"
	}
	repeatTime, err:=strconv.Atoi(repeatTimeEnv)
	
	if err!=nil{
		return nil
	}

	var db *sql.DB
	for ;repeatTime>0; repeatTime--{
		db, err=openDB(driver_name, dsn)
		if db!=nil && err==nil{
			dm.db=db
			log.Println("Database connected!!!")
			return nil
		}else{
			log.Println("Can't connect to database, because of:")
			log.Println(err.Error())
			log.Printf("Retry after %d seconds", waitTime)
			time.Sleep(time.Duration(waitTime)*time.Second)
		}
	}
	return ErrCanNotConnectToDB
}