load("@std//app.star", "app")
load("@std//schema.star", "s")

api = app.new()

PublicProfile = s.object("PublicProfile", {
    "id": s.int(),
    "username": s.string(),
})

def get_profile(ctx):
    # Returns a payload with private database fields; stargo strips undeclared keys
    return 200, {
        "id": 101,
        "username": "alice",
        "password_hash": "$2a$12$e884898da28047151d0e56f8dc6292773603d0d6aabbdd62a11ef721d1542d8",
        "internal_tenant_key": 9999,
    }

api.get(
    "/profile",
    summary = "Demonstrates egress response masking",
    output = {200: PublicProfile},
    handler = get_profile,
)