1. [Notification Service](#notification-service)
	1. [Command Message: Sending a mail notification](#command-message-sending-a-mail-notification)
	2. [hello](#hello)


# Notification Service
## Command Message: Sending a mail notification
Message channel: sending-email-notification
Command message format: using JSON format
```json
{
	"from":"email1@gmail.com",
	"to":"email2@gmail.com",
	"subject":"Dinner Invitation",
	"body":"Dear ..."
}
```

