// Package main shows how to build native Go functions and expose
// them to Starlark scripts through the @native// namespace.
package main

import (
	"fmt"
	"log"
	"net/http"

	"go.starlark.net/starlark"

	"github.com/ju4n97/stargo"
)

// main boots the stargo runtime, registers the native game functions, and starts the server.
func main() {
	gameModule := starlark.StringDict{
		"attack": starlark.NewBuiltin("game.attack", builtinAttack),
		"heal":   starlark.NewBuiltin("game.heal", builtinHeal),
	}

	app, err := stargo.New("main.star",
		stargo.WithNativeModule("game", gameModule),
	)
	if err != nil {
		log.Fatalf("failed to compile engine: %v", err)
	}
	defer app.Close()

	fmt.Println("Game server running on http://127.0.0.1:8080")
	if err := http.ListenAndServe("127.0.0.1:8080", app); err != nil {
		log.Printf("server stopped: %v", err)
	}
}

// builtinAttack reduces target health by the attack damage minus armor reduction.
func builtinAttack(_ *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var targetHP, damage int
	armor := 0

	if err := starlark.UnpackArgs(b.Name(), args, kwargs,
		"target_hp", &targetHP,
		"damage", &damage,
		"armor?", &armor,
	); err != nil {
		return nil, err
	}

	// Calculate net damage with a minimum of 1
	effectiveDamage := max(1, damage-armor)
	remainingHP := max(0, targetHP-effectiveDamage)
	isDefeated := remainingHP == 0

	out := starlark.NewDict(3)
	_ = out.SetKey(starlark.String("damage_dealt"), starlark.MakeInt(effectiveDamage))
	_ = out.SetKey(starlark.String("remaining_hp"), starlark.MakeInt(remainingHP))
	_ = out.SetKey(starlark.String("is_defeated"), starlark.Bool(isDefeated))

	return out, nil
}

// builtinHeal restores health points without exceeding the maximum health limit.
func builtinHeal(_ *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var currentHP, amount int
	maxHP := 100

	if err := starlark.UnpackArgs(b.Name(), args, kwargs,
		"current_hp", &currentHP,
		"amount", &amount,
		"max_hp?", &maxHP,
	); err != nil {
		return nil, err
	}

	newHP := min(maxHP, currentHP+amount)
	healedAmount := newHP - currentHP

	out := starlark.NewDict(2)
	_ = out.SetKey(starlark.String("healed_amount"), starlark.MakeInt(healedAmount))
	_ = out.SetKey(starlark.String("new_hp"), starlark.MakeInt(newHP))

	return out, nil
}
