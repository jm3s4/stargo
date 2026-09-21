load("@std//route.star", "route")
load("@std//uuid.star", "uuid")

def hello_handler(ctx):
    return 200, {
        "message": "Hello from stargo",
        "request_id": uuid.v7(),
    }

route.get("/", summary = "Service root endpoint", handler = hello_handler)