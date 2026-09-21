load("@std//app.star", "app")
load("@std//sql.star", "sql")
load("@std//problem.star", "problem")

api = app.new()
db = sql.sqlite(url = "file:sample13?mode=memory&cache=shared", max_open = 1)
db.exec("CREATE TABLE IF NOT EXISTS accounts (id INTEGER PRIMARY KEY, balance INTEGER)")
db.exec("INSERT OR IGNORE INTO accounts (id, balance) VALUES (1, 100), (2, 50)")

def transfer_handler(ctx):
    amount = 30

    def atomic_transfer(tx):
        sender = tx.query_one("SELECT balance FROM accounts WHERE id = 1")
        if sender["balance"] < amount:
            # Returning a problem triggers automatic transaction rollback
            return problem.new(422, "Insufficient funds")

        tx.exec("UPDATE accounts SET balance = balance - :a WHERE id = 1", a = amount)
        tx.exec("UPDATE accounts SET balance = balance + :a WHERE id = 2", a = amount)
        return True

    res = db.tx(atomic_transfer)
    if not res:
        return 500, {"error": "Transaction failed"}

    return 200, {"status": "transfer completed"}

api.post("/transfer", handler = transfer_handler)