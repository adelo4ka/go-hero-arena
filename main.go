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
		fmt.Println(" ")
		fmt.Print("КРИТИЧЕСКИЙ УРОН!")

	}
	target.HP = target.HP - damage
	if target.HP < 0 {
		target.HP = 0
	}
	fmt.Println(" ")
	fmt.Printf("Герой: %s аттакует героя: %s / Урон: %d / У героя: %s осталось HP: %d\n", h.Name, target.Name, damage, target.Name, target.HP)
}

func (h *Hero) Heal() {
	if h.Inventory["Зелье"] > 0 {
		h.Inventory["Зелье"]--
		h.HP += 40
		fmt.Println(" ")
		fmt.Printf("Герой %s выпил зелье! Теперь HP: %d\n", h.Name, h.HP)
	}
}

func Fight(h1, h2 *Hero) {
	for {
		if h1.HP <= 0 {
			fmt.Println(" ")
			fmt.Println("Бой окончен! Победитель:", h2.Name)
			break
		} else if h1.HP <= 40 && h1.Inventory["Зелье"] > 0 {
			h1.Heal()
		} else {
			h1.Attack(h2)
		}

		if h2.HP <= 0 {
			fmt.Println(" ")
			fmt.Println("Бой окончен! Победитель:", h1.Name)
			break
		} else if h2.HP <= 40 && h2.Inventory["Зелье"] > 0 {
			h2.Heal()
		} else {
			h2.Attack(h1)
		}
	}
}

func main() {
	fmt.Println("АРЕНА ГЕРОЕВ")

	heroes := []Hero{
		{Name: "Лучник", HP: 60, DamageBase: 30, Inventory: map[string]int{"Зелье": 1}},
		{Name: "Воин", HP: 150, DamageBase: 15, Inventory: map[string]int{"Зелье": 2}},
		{Name: "Маг", HP: 70, DamageBase: 35, Inventory: map[string]int{"Зелье": 1}},
		{Name: "Жнец", HP: 100, DamageBase: 20, Inventory: map[string]int{"Зелье": 1}},
	}
	for i, hero := range heroes {
		fmt.Printf("%d ", i+1)
		hero.PrintInfo()
	}

	var choice1, choice2 int
	fmt.Println(" ")
	fmt.Print("Выберите номер первого героя:")
	_, err := fmt.Scan(&choice1)
	if err != nil || choice1 < 1 || choice1 > len(heroes) {
		fmt.Println("Ошибка: нужно ввести корректный номер героя из списка!")
		return
	}

	fmt.Print("Выберите номер второго героя:")
	_, err2 := fmt.Scan(&choice2)
	if err2 != nil || choice2 < 1 || choice2 > len(heroes) {
		fmt.Println("Ошибка: нужно ввести корректный номер героя из списка!")
		return
	}

	if choice1 == choice2 {
		fmt.Println("Ошибка: Выбран один и тот же герой")
		return
	}

	fmt.Println(" ")
	fmt.Println("БОЙ!")

	Fight(&heroes[choice1-1], &heroes[choice2-1])
}
