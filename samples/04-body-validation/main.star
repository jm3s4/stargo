load("@std//route.star", "route")
load("@std//schema.star", "s")

UserContract = s.object({
    "username": s.string(min_len = 3, max_len = 30, pattern = r"^[a-z0-9_]+$"),
    "email": s.string(format = "email"),
    "age": s.int(min = 18),
}, required = ["username", "email", "age"])

def create_user(ctx):
    # ctx.body is pre-validated; invalid requests halt automatically with HTTP 422
    return 201, {
        "created": True,
        "user": ctx.body,
    }

route.post(
    "/users",
    summary = "Register user with schema validation",
    input = {"body": UserContract},
    handler = create_user,
)