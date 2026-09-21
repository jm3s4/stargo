load("@std//app.star", "app")
load("@std//env.star", "env")

api = app.new(
    title = "Configured Service",
    version = "1.0.0",
    host = "127.0.0.1",
    port = env.int("PORT", default = 8080),
    max_body_size = "1MB",
    read_timeout = "15s",
    write_timeout = "15s",
    cors = {
        "origins": env.list("CORS_ORIGINS", default = ["http://localhost:3000"]),
        "methods": ["GET", "POST"],
        "headers": ["Authorization", "Content-Type"],
    },
    telemetry = {
        "service_name": "configured-app",
        "log_level": "debug",
        "log_format": "json",
        "redact": ["password", "token"],
    },
)

def status_handler(ctx):
    return 200, {"status": "configured", "method": ctx.method}

api.get("/status", handler = status_handler)