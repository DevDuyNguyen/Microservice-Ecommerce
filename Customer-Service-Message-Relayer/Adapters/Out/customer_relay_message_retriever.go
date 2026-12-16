package OutputAdapters

import (
	OutputPorts "Customer-Service-Message-Relayer/Application/Ports/Out"
	MyLogger "Customer-Service-Message-Relayer/helpers/Logger"
	"errors"
	"log"
)

type CustomerRelayMessageRetriever struct {
	dbMgr *DatabaseManager
	logger MyLogger.LoggerI
}

func NewCustomerRelayMessageRetriever(dbMgr *DatabaseManager, logger MyLogger.LoggerI) (*CustomerRelayMessageRetriever, error){
	if dbMgr==nil{
		return nil, errors.New("DatabaseManager is not provided")
	}
	if logger==nil{
		return nil, errors.New("Logger is not provided")
	}

	return &CustomerRelayMessageRetriever{
		dbMgr: dbMgr,
		logger: logger,
	}, nil
}

func (a *CustomerRelayMessageRetriever) RetrieveNMessageForRelaying(no_message_for_relaying int) ([]OutputPorts.CommandMessage, error){
	messages:=[]OutputPorts.CommandMessage{}

	rows,err:=a.dbMgr.GetDBConnection().Query("SELECT id, Message FROM RelayMessage LIMIT $1", no_message_for_relaying)
	if err!=nil{
		a.logger.PrintError(err.Error(), map[string]string{"location":"CustomerRelayMessageRetriever.RetrieveNMessageForRelaying()"})
		return nil, ErrSomeThingWentWrong
	}
	defer rows.Close()

	for rows.Next(){
		tmp:=OutputPorts.CommandMessage{}
		err:=rows.Scan(&tmp.ID, &tmp.Message)
		if err!=nil{
			a.logger.PrintError(err.Error(), map[string]string{"location":"CustomerRelayMessageRetriever.RetrieveNMessageForRelaying()"})
			return nil, ErrSomeThingWentWrong
		}
		messages = append(messages, tmp)
	}
	//check if there is any error happen during iteration of Rows.Next()
	err=rows.Err()
	if err!=nil{
		a.logger.PrintError(err.Error(), map[string]string{"location":"CustomerRelayMessageRetriever.RetrieveNMessageForRelaying()"})
		return nil, ErrSomeThingWentWrong
	}

	return messages, nil

}
func (a *CustomerRelayMessageRetriever) RemoveCommandMessageByID(id int) {
	_, err:=a.dbMgr.GetDBConnection().Exec("DELETE FROM RelayMessage WHERE id=$1", id)
	// if err!=nil{
	// 	a.logger.PrintError(err.Error(), map[string]string{"location":"CustomerRelayMessageRetriever.RetrieveNMessageForRelaying()"})
	// 	return ErrSomeThingWentWrong
	// }
	if err!=nil{
		log.Panicf("Cannot remove a message id, error: %v", err)
	}
}