package OutputAdapters

import (
	DomainObjects "NotificationService/Application/Domain/Domain-Objects"
	"log"
	"os"
	"strconv"

	"github.com/wneessen/go-mail"
)

//This adapter implements the output port ForSendingAnEmail
type MailServiceAdapter struct {
}

func NewMailServiceAdapter()(*MailServiceAdapter, error){
	return &MailServiceAdapter{},nil
}

func (*MailServiceAdapter) getMailConnection() (*mail.Client, error){
	var smtpAuthType mail.SMTPAuthType
	var tlsPolicy mail.TLSPolicy
	hasSMTPAuth:= os.Getenv("HAS_SMTP_AUTH")=="1";
	hasTLSPolicy:= os.Getenv("HAS_TLS_POLICY")=="1";
	port,err:=strconv.Atoi(os.Getenv("MAIL_SERVER_PORT"))
	if err!=nil{
		log.Panicf("unknown error: %v", err)
	}


	if hasSMTPAuth==true{
		smtpAuthType=mail.SMTPAuthAutoDiscover
	}else{
		smtpAuthType=mail.SMTPAuthNoAuth
	}
	if hasTLSPolicy==true{
		tlsPolicy=mail.TLSOpportunistic
	}else{
		tlsPolicy=mail.NoTLS
	}

	client,err:=mail.NewClient(os.Getenv("MAIL_SERVER_HOST"), mail.WithPort(port),
		mail.WithSMTPAuth(smtpAuthType), mail.WithTLSPortPolicy(tlsPolicy),
		mail.WithUsername(os.Getenv("USER_NAME")), mail.WithPassword(os.Getenv("PASSWORD")),
	)
	if err!=nil{
		return nil, err
	}

	return client, nil
}

func (adapter *MailServiceAdapter) SendAnEmail(email DomainObjects.Email) (error){
	message := mail.NewMsg()
	if err := message.From(email.From); err != nil {
		log.Fatalf("failed to set From address: %s", err)
		return err
	}
	if err := message.To(email.To); err != nil {
		log.Fatalf("failed to set To address: %s", err)
		return err
	}
	message.Subject(email.Subject)
	message.SetBodyString(mail.TypeTextHTML, email.Body)
	client, err := adapter.getMailConnection()
	defer client.Close()
	if err != nil {
		log.Fatalf("failed to create mail client: %s", err)
		return err
	}
	if err := client.DialAndSend(message); err != nil {
		log.Fatalf("failed to send mail: %s", err)
		return err
	}
	return nil
}