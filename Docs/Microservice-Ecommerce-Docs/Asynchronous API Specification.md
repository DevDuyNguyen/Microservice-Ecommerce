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

Topic: customer.updated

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

Topic: customer.status.updated

```json
{
    "id":111,
    "state":"active"
}
```

Topic: customer.password.updated

```json
{
    "id":111,
    "update_data":{
        "password":"...",
        "update_time":"..."
    }
}
```


# Order saga

Orchestrated by Order Service. Exchange: `order-saga` (topic, durable), from env `ORDER_SAGA_EXCHANGE`. Messages can be delivered more than once, so every consumer must be idempotent (key: `saga_id` + routing key).

## Inbound Command Messages

| Routing key | Handled by | Possible replies |
|---|---|---|
| `stock.reserve` | Inventory Service | `StockReserved`, `StockRejected` |
| `stock.release` (compensation) | Inventory Service | `StockReleased` |
| `payment.charge` | Payment Service | `PaymentCharged`, `PaymentDeclined` |

All commands have the same body, in JSON:

```json
{
    "saga_id":"57b2b04e-65fe-45fd-aae1-59960a5db6da",
    "order_id":1,
    "customer_id":1,
    "product_id":1,
    "quantity":2,
    "amount":200
}
```

## Reply Message

Routing key: `saga.reply`, consumed by Order Service.

```json
{
    "saga_id":"57b2b04e-65fe-45fd-aae1-59960a5db6da",
    "event":"StockReserved"
}
```
