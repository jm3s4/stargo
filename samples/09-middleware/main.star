load("@std//app.star", "app")

api = app.new()

def api_key_guard(ctx, next):
    token = ctx.headers.get("x-api-key")
    if token != "secret-admin-token":
        return 401, {"error": "Invalid or missing X-API-Key header"}
    return next(ctx)

def protected_handler(ctx):
    return 200, {"status": "access granted"}

api.use(api_key_guard)
api.get("/secure", handler = protected_handler)