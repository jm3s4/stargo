load("@std//app.star", "app")
load("@std//schema.star", "s")
load("@native//game", "attack", "heal")

api = app.new(
    title = "Game Actions API",
    version = "1.0.0",
)

AttackRequest = s.object({
    "target_hp": s.int(min = 1, description = "Current health points of the target"),
    "damage": s.int(min = 1, description = "Incoming attack power"),
    "armor": s.int(min = 0, default = 0, description = "Target defense armor"),
}, required = ["target_hp", "damage"])

HealRequest = s.object({
    "current_hp": s.int(min = 0, description = "Current player health"),
    "amount": s.int(min = 1, description = "Healing potion points"),
    "max_hp": s.int(min = 1, default = 100, description = "Maximum health cap"),
}, required = ["current_hp", "amount"])

def handle_attack(ctx):
    body = ctx.body

    # Call native Go function to resolve the attack
    result = attack(
        target_hp = body["target_hp"],
        damage = body["damage"],
        armor = body.get("armor", 0),
    )

    return 200, result

def handle_heal(ctx):
    body = ctx.body

    # Call native Go function to resolve the heal
    result = heal(
        current_hp = body["current_hp"],
        amount = body["amount"],
        max_hp = body.get("max_hp", 100),
    )

    return 200, result

api.post(
    "/game/attack",
    summary = "Calculate attack damage and target status in Go",
    input = {"body": AttackRequest},
    handler = handle_attack,
)

api.post(
    "/game/heal",
    summary = "Restore health points capped at max_hp in Go",
    input = {"body": HealRequest},
    handler = handle_heal,
)