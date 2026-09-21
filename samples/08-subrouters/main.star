load("@std//app.star", "app")
load("./users.star", "users")

api = app.new()
api.mount("/v1/users", users)