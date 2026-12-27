1. [Notification Service](#notification-service)
   1. [Command Message: Sending a mail notification](#command-message-sending-a-mail-notification)
   2. [hello](#hello)

# Notification Service

## Inbound Command Message: Sending a mail notification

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

# Customer serivce

## Outbound Event Message: New customer account

Message channel: customer-account-update-notification

Event message format: JSON

Topic: customer.created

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

## Outbound Event Message: Update customer account

Message channel: customer-account-update-notification

Event message format: JSON

Topic: customer.updated. For full customer update.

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

Topic: customer.status.updated. For only customer's status update.

```json
{
    "id":111,
    "status":"active"
}
```

Topic: customer.password.updated. For only customer's address update.

```json
{
    "id":111,
    "password":"...",
    "update_time":"..."
}
```
