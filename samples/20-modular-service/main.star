load("@std//app.star", "app")
load("@std//env.star", "env")
load("@std//openapi.star", "openapi")
load("//routes/health.star", "health")
load("//routes/orders.star", "orders")

api = app.new(
    title = "Order Management Service",
    version = "1.0.0",
    host = "127.0.0.1",
    port = env.int("PORT", default = 8080),
    max_body_size = "5MB",
    cors = {
        "origins": env.list("CORS_ORIGINS", default = ["*"]),
        "methods": ["GET", "POST", "PUT", "DELETE"],
    },
    telemetry = {
        "service_name": "order-service",
        "log_level": "info",
        "log_format": "text",
        "redact": ["password", "token", "credit_card"],
    },
)

def audit_logger(ctx, next):
    return next(ctx)

api.use(audit_logger)

api.get("/openapi.json", handler = openapi.json())
api.get("/docs", handler = openapi.elements())

api.mount("/health", health)
api.mount("/v1/orders", orders)
