# Notification Service (Go)

Project thực hành notification service theo **Hexagonal Architecture (Ports & Adapters: adapter in / adapter out)** kết hợp **Circuit Breaker pattern**.

- **API** (`cmd/api`): nhận request HTTP, lưu notification vào PostgreSQL (status `pending`), đẩy job vào RabbitMQ.
- **Worker** (`cmd/worker`): đọc job từ RabbitMQ, gửi qua Email / SMS (mock, log ra console), cập nhật status `sent` / `failed`, tự retry, đưa vào DLQ khi quá số lần thử.

## Kiến trúc

```
             ADAPTER IN                    CORE                          ADAPTER OUT
 HTTP handler ──> port/in.NotificationUseCase ─> NotificationService ─> port/out.NotificationRepository ─> postgres
                                                        └─────────────> port/out.EventPublisher ─> [CircuitBreaker] ─> rabbitmq
 AMQP consumer ─> port/in.DeliveryUseCase ─────> DeliveryService ────> port/out.Sender ─> [CircuitBreaker] ─> email / sms (mock)
```

Quy tắc phụ thuộc: **adapter → port ← core**. Core (`internal/core`) không import gì từ HTTP, pgx hay amqp.
Circuit breaker là một **decorator** implement đúng interface của outbound port, nên core không biết đến nó.

```
backend/
├── cmd/
│   ├── api/main.go              # composition root: nối adapter với core
│   └── worker/main.go
├── internal/
│   ├── core/                    # ❤ business logic, không phụ thuộc hạ tầng
│   │   ├── domain/              # entity Notification, validate, chuyển trạng thái
│   │   ├── port/in/             # inbound ports (use case interfaces)
│   │   ├── port/out/            # outbound ports (repository, publisher, sender)
│   │   └── service/             # implement inbound ports
│   ├── adapter/
│   │   ├── in/httpapi/          # REST → use case
│   │   ├── in/amqpconsumer/     # RabbitMQ → use case (ack / retry / DLQ)
│   │   ├── out/postgres/        # repository bằng pgx
│   │   ├── out/rabbitmq/        # publisher (publisher confirms)
│   │   ├── out/sender/          # mock email / sms
│   │   └── out/resilience/      # circuit breaker decorators
│   ├── platform/broker/         # kết nối + khai báo topology RabbitMQ
│   └── config/                  # đọc biến môi trường
├── pkg/circuitbreaker/          # circuit breaker tự viết (Closed / Open / HalfOpen) + test
├── migrations/001_init.sql
└── docker-compose.yml           # postgres:16, rabbitmq:4-management
```

## Circuit breaker

`pkg/circuitbreaker` là bản tự cài đặt (không dùng thư viện) để học:

```
          lỗi liên tiếp >= FailureThreshold
 Closed ───────────────────────────────────> Open ── (gọi bị từ chối ngay: ErrOpen)
   ^                                           │
   │ request thử thành công                    │ hết OpenTimeout
   │                                           v
   └─────────────────────────────────────── HalfOpen ──(request thử lỗi)──> Open
```

- Mỗi sender có **breaker riêng**: provider SMS hỏng không chặn email.
- Khi breaker đang mở, sender trả `out.ErrSenderUnavailable` → `DeliveryService` **không tính là một lần thử** (không tăng `attempts`), chỉ hẹn retry.
- Publisher ở API cũng được bọc breaker: RabbitMQ chết thì API trả `503` ngay thay vì treo.

## Chạy

Yêu cầu: Go 1.25+, Docker.

```bash
cd backend
docker compose up -d          # Postgres :5434, RabbitMQ :5673, UI http://localhost:15673 (guest/guest)

go run ./cmd/api              # terminal 1, http://localhost:8090
go run ./cmd/worker           # terminal 2
```

(Có `Makefile`: `make up`, `make api`, `make worker`, `make test`.)
Cổng được chọn để tránh đụng các project khác đang chạy trên máy (8080, 5432/5433, 15672).

## API

| Method | Path | Mô tả |
|---|---|---|
| `POST` | `/notifications` | Tạo notification → `202 Accepted` |
| `GET` | `/notifications/{id}` | Xem trạng thái |
| `GET` | `/notifications?status=&channel=&limit=&offset=` | Danh sách (mới nhất trước) |
| `GET` | `/healthz` | Kiểm tra Postgres + RabbitMQ |

```bash
curl -X POST localhost:8090/notifications -H "Content-Type: application/json" \
  -d '{"channel":"email","recipient":"a@b.com","subject":"Hi","body":"Hello"}'

curl -X POST localhost:8090/notifications -H "Content-Type: application/json" \
  -d '{"channel":"sms","recipient":"+84901234567","body":"OTP 1234"}'
```

PowerShell:

```powershell
Invoke-RestMethod -Method Post http://localhost:8090/notifications -ContentType application/json `
  -Body '{"channel":"email","recipient":"a@b.com","subject":"Hi","body":"Hello"}'
```

## Thử circuit breaker và retry

Chạy worker với sender luôn lỗi (PowerShell):

```powershell
$env:SENDER_FAIL_RATE="1"; $env:CB_FAILURE_THRESHOLD="3"; $env:CB_OPEN_TIMEOUT="6s"; $env:RETRY_DELAY="2s"; $env:MAX_ATTEMPTS="4"
go run ./cmd/worker
```

Gửi vài email rồi quan sát log:

1. Sau 3 lỗi: `circuit breaker state changed breaker=email-sender from=closed to=open`
2. Message nằm ở `notifications.email.retry.2s`, cứ 2s quay về `notifications.email`; khi breaker mở thì bị từ chối mà `attempts` không tăng.
3. Sau 6s: `open -> half-open`, cho 1 request thử; lỗi → `half-open -> open`.
4. Notification đạt `MAX_ATTEMPTS` → status `failed`, message vào `notifications.dlq`.
5. Dừng worker, chạy lại với `$env:SENDER_FAIL_RATE="0"` → các notification còn `pending` được gửi xong.

## RabbitMQ topology

```
exchange "notifications" (direct) ──email──> notifications.email ──> worker
                                  └──sms───> notifications.sms   ──> worker
worker lỗi tạm thời ──> notifications.<channel>.retry.<delay>   (x-message-ttl, dead-letter về work queue)
worker bỏ cuộc      ──> notifications.dlq
```

Độ trễ retry nằm trong **tên** retry queue: queue argument không sửa được sau khi tạo, nên đổi `RETRY_DELAY` sẽ tạo queue mới thay vì lỗi `PRECONDITION_FAILED`.

## Cấu hình (biến môi trường)

Xem `.env.example`. Mọi biến đều có giá trị mặc định khớp với `docker-compose.yml`.

| Biến | Mặc định | |
|---|---|---|
| `HTTP_ADDR` | `:8090` | |
| `DATABASE_URL` | `postgres://notify:notify@localhost:5434/notify?sslmode=disable` | |
| `AMQP_URL` | `amqp://guest:guest@localhost:5673/` | |
| `CORS_ORIGIN` | `http://localhost:3000` | cho frontend Next.js |
| `MAX_ATTEMPTS` | `5` | số lần gửi thật tối đa |
| `RETRY_DELAY` | `5s` | |
| `WORKER_CONCURRENCY` | `4` | goroutine mỗi queue |
| `SENDER_FAIL_RATE` | `0` | 0..1, xác suất mock sender lỗi |
| `SENDER_LATENCY` | `100ms` | |
| `CB_FAILURE_THRESHOLD` | `5` | |
| `CB_OPEN_TIMEOUT` | `15s` | |
| `CB_HALF_OPEN_MAX_REQUESTS` | `1` | |

## Test

```bash
go test ./...
```

- `pkg/circuitbreaker`: các chuyển trạng thái, giới hạn half-open, bộ lọc `IsFailure` (đồng hồ giả).
- `internal/core/domain`: validate.
- `internal/core/service`: use case với fake port: gửi được, retry rồi bỏ cuộc, breaker mở không tốn lượt thử, idempotent.

Core test không cần DB hay broker, đó là lợi ích chính của ports & adapters.

## Gợi ý bài tập tiếp theo

- **Transactional outbox**: hiện tại nếu lưu DB xong mà publish lỗi thì notification kẹt ở `pending` (API trả `503` kèm `id`). Ghi event vào bảng `outbox` trong cùng transaction, rồi có relay đẩy sang RabbitMQ.
- **Reconnect** RabbitMQ khi mất kết nối (hiện tại worker thoát và cần được restart).
- **Exponential backoff**: nhiều retry queue (`retry.2s`, `retry.10s`, `retry.1m`) chọn theo `attempts`.
- Thêm adapter mới (webhook, push) chỉ bằng cách implement `out.Sender`; core giữ nguyên.
- Metrics trạng thái breaker (Prometheus), template cho nội dung, rate limit theo người nhận.
- Chuyển breaker ra lưu trạng thái chung (Redis) khi chạy nhiều worker.
