load("@std//app.star", "app")
load("@std//problem.star", "problem")
load("@std//http.star", "http")

api = app.new()

def find_account(ctx):
    account_id = ctx.query.get("id")

    if not account_id:
        return problem.new(
            http.STATUS_BAD_REQUEST,
            detail = "Query parameter 'id' is required",
        )

    if account_id == "0":
        return problem.new(
            http.STATUS_FORBIDDEN,
            detail = "Account is suspended",
            reason = "TENANT_LOCKED",
        )

    if account_id != "42":
        return problem.new(
            http.STATUS_NOT_FOUND,
            detail = "Account " + account_id + " does not exist",
        )

    return 200, {"id": 42, "name": "Production Account"}

api.get("/account", summary = "RFC 9457 Problem Details error handling", handler = find_account)