package main

import (
	"fmt"
	"math/rand/v2"
)

type Hero struct {
	Name       string
	HP         int
	DamageBase int
	Inventory  map[string]int
}

func (h Hero) PrintInfo() {
	fmt.Printf("Герой: %s / Здоровье: %d / Базовый урон: %d\n", h.Name, h.HP, h.DamageBase)
}

func (h Hero) Attack(target *Hero) {
	damage := h.DamageBase
	if rand.IntN(100) < 25 {
		damage *= 2
		fmt.Println("КРИТИЧЕСКИЙ УРОН!")
		target.HP = target.HP - damage
		fmt.Printf("КРИТИЧЕСКИЙ УРОН! Герой: %s аттакует героя: %s / Урон: %d / У героя: %s осталось HP: %d\n", h.Name, target.Name, damage, target.Name, target.HP)
	}
	target.HP = target.HP - h.DamageBase
	fmt.Printf("Герой: %s аттакует героя: %s / Урон: %d / У героя: %s осталось HP: %d\n", h.Name, target.Name, h.DamageBase, target.Name, target.HP)

	if target.HP < 0 {
		target.HP = 0
	}
}

func (h *Hero) Heal() {
	if h.Inventory["Зелье"] > 0 {
		h.Inventory["Зелье"]--
		h.HP += 40
		fmt.Println("Герой похилился:", h.HP)
	}
}

func Fight(h1, h2 *Hero) {
	for {
		if h1.HP > 0 {
			h1.Attack(h2)
		} else if h2.HP <= 40 && h2.Inventory["Зелье"] > 0 {
			h2.Heal()
		} else {
			fmt.Println("Бой окончен! Победитель: ", h2.Name)
			break
		}

		if h2.HP > 0 {
			h2.Attack(h1)
		} else if h1.HP <= 40 && h1.Inventory["Зелье"] > 0 {
			h1.Heal()
		} else {
			fmt.Println("Бой окончен! Победитель: ", h1.Name)
			break
		}
	}
}

func main() {
	fmt.Println("АРЕНА ГЕРОЕВ")

	h1 := Hero{Name: "Лучник", HP: 60, DamageBase: 30, Inventory: map[string]int{"Зелье": 1}}
	h2 := Hero{Name: "Воин", HP: 150, DamageBase: 15, Inventory: map[string]int{"Зелье": 2}}

	h1.PrintInfo()
	h2.PrintInfo()

	fmt.Println("БОЙ!")
	Fight(&h1, &h2)
}
