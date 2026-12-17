package services

import (
	OutputAdapters "Customer-Service-Message-Relayer/Adapters/Out"
	OutputPorts "Customer-Service-Message-Relayer/Application/Ports/Out"
	MyLogger "Customer-Service-Message-Relayer/helpers/Logger"
	"errors"
	"log"
	"os"
	"strconv"
	"time"
)

type MessageRelayingService struct {
	forRetrievingToBeRelayedMessage OutputPorts.ForRetrievingToBeRelayedMessage
	forPublisingCommandMessage OutputPorts.ForPublisingCommandMessage
	logger MyLogger.LoggerI
}

func NewMessageRelayingService(
forRetrievingToBeRelayedMessage OutputPorts.ForRetrievingToBeRelayedMessage,
forPublisingCommandMessage OutputPorts.ForPublisingCommandMessage,
logger MyLogger.LoggerI) (*MessageRelayingService){

	if forRetrievingToBeRelayedMessage==nil{
		log.Panicf("ForRetrievingToBeRelayedMessage is not provided")
	}
	if forPublisingCommandMessage==nil{
		log.Panicf("ForPublisingCommandMessage is not provided")
	}
	if logger==nil{
		log.Panicf("logger is not provided")
	}

	return &MessageRelayingService{
		forRetrievingToBeRelayedMessage: forRetrievingToBeRelayedMessage,
		forPublisingCommandMessage: forPublisingCommandMessage,
		logger: logger,
	}
}

func (a *MessageRelayingService) StartRelayingMessages() error{
	var last_messsage_fetch_time time.Time
	var message_accumulation_time time.Duration
	raw, err:=strconv.Atoi(os.Getenv("FETCH_RESET_TIME"))
	if err!=nil{
		a.logger.PrintError(err.Error(), map[string]string{"location":"MessageRelayingService.StartRelayingMessages()"})
		return err
	}
	fetch_reset_time:=time.Duration(raw*int(time.Second)) 

	no_message_for_relaying, err:=strconv.Atoi(os.Getenv("NO_MESSAGE_TO_BE_RELAYED"))
	if err!=nil{
		a.logger.PrintError(err.Error(), map[string]string{"location":"MessageRelayingService.StartRelayingMessages()"})
		return err
	}

	var relay_messages []OutputPorts.CommandMessage
	message_id_chan:=make(chan int, no_message_for_relaying)
	var process_message_id int


	for{
		relay_messages, err=a.forRetrievingToBeRelayedMessage.RetrieveNMessageForRelaying(no_message_for_relaying)

		// fmt.Printf("no of relay message: %d", len(relay_messages))

		if err!=nil{
			if errors.Is(err, OutputAdapters.ErrSomeThingWentWrong){
				return err
			} else{
				log.Panicf("Unknown error: %v", err)
			}
		}
		last_messsage_fetch_time=time.Now()

		for _,message:= range relay_messages{
			go func(m OutputPorts.CommandMessage,c chan <-int){
				is_success,err:=a.forPublisingCommandMessage.PublishCommandForCustomerAccountEmailVerification(message)
				if err!=nil{
					if errors.Is(err, OutputAdapters.ErrSomeThingWentWrong){
						c<-(-1)
					} else{
						log.Panicf("Unknown error: %v", err)
					}
				} else if is_success{
					c<-m.ID
				} else{ //is_success==false
					c<-(-1)
				}
			}(message, message_id_chan)
		}

		for i:=0; i<len(relay_messages); i+=1{
			process_message_id=<-message_id_chan
			if process_message_id!=-1{
				a.forRetrievingToBeRelayedMessage.RemoveCommandMessageByID(process_message_id)
			}
		}

		message_accumulation_time=time.Now().Sub(last_messsage_fetch_time)
		if message_accumulation_time<fetch_reset_time{
			time.Sleep(fetch_reset_time-message_accumulation_time)
		}
	}
}
	