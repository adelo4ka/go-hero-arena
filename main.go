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

type Fighter interface {
	GetName() string
	IsAlive() bool
	TakeDamage(amount int)
	MakeMove(target Fighter)
	PrintInfo()
	GetHP() int
}

func (h Hero) PrintInfo() {
	fmt.Printf("Герой: %s / Здоровье: %d / Базовый урон: %d\n", h.Name, h.HP, h.DamageBase)
}

func (h Hero) GetName() string {
	return h.Name
}

func (h Hero) GetHP() int {
	return h.HP
}

func (h Hero) IsAlive() bool {
	return h.HP > 0
}

func (h *Hero) TakeDamage(amount int) {
	h.HP -= amount

	if h.HP < 0 {
		h.HP = 0
	}
}

func (h *Hero) MakeMove(target Fighter) {
	if h.HP <= 40 && h.Inventory["Зелье"] > 0 {
		h.Heal()
	} else {
		damage := h.DamageBase
		if rand.IntN(100) < 25 {
			damage *= 2
			fmt.Println(" ")
			fmt.Print("КРИТИЧЕСКИЙ УРОН!")

		}
		target.TakeDamage(damage)
		fmt.Println(" ")
		fmt.Printf("Герой: %s аттакует героя: %s / Урон: %d / У героя: %s осталось HP: %d\n", h.Name, target.GetName(), damage, target.GetName(), target.GetHP())
	}
}

func (h *Hero) Heal() {
	if h.Inventory["Зелье"] > 0 {
		h.Inventory["Зелье"]--
		h.HP += 40
		fmt.Println(" ")
		fmt.Printf("Герой %s выпил зелье! Теперь HP: %d\n", h.Name, h.HP)
	}
}

func Fight(f1, f2 Fighter) {
	for {
		if !f1.IsAlive() {
			fmt.Println(" ")
			fmt.Println("Бой окончен! Победитель:", f2.GetName())
			break
		} else {
			f1.MakeMove(f2)
		}

		if !f2.IsAlive() {
			fmt.Println(" ")
			fmt.Println("Бой окончен! Победитель:", f1.GetName())
			break
		} else {
			f2.MakeMove(f1)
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
