load("@std//app.star", "app")
load("@std//schema.star", "s")

api = app.new()

UserContract = s.object({
    "username": s.string(min_len = 3, max_len = 30, pattern = r"^[a-z0-9_]+$"),
    "email": s.string(format = "email"),
    "age": s.int(min = 18),
}, required = ["username", "email", "age"])

def create_user(ctx):
    return 201, {
        "created": True,
        "user": ctx.body,
    }

api.post(
    "/users",
    summary = "Create user with schema validation",
    input = {"body": UserContract},
    handler = create_user,
)