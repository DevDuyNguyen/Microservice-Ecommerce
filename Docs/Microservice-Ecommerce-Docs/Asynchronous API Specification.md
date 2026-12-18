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

## Event Message: New customer account

Message channel: customer-account-update-notification

Event message format: JSON

Topic: new-customer

```json
{
    "id":12
    "name":"Duy Nguyen",
	"email": "Duy3@gmail.com",
    "phone_number": "0454128401",
    "password": "...",
    "status": "active"
    "physical_address": "2 Lincoln Memorial Cir NW, Washington, District of Columbia 20024, United States"
}
```

## Event Message: Update customer account

Message channel: customer-account-update-notification

Event message format: JSON

Topic: customer-update

```json
{
    "object_under_update":"whole",
    "update_data":{
        {
            "id":12
            "name":"Duy Nguyen",
        	"email": "Duy3@gmail.com",
            "phone_number": "0454128401",
            "password": "...",
            "status": "active"
            "physical_address": "2 Lincoln Memorial Cir NW, Washington, District of Columbia 20024, United States"
        }
    }
}
```

```json
{
    "object_under_update":"status", //can be apply for other fields, 
    //except password
    "update_data":"active"
}
```

```json
{
    "object_under_update":"password",
    "update_data":{
        "password":"...",
        "update_time":"..."
    }
}
```






