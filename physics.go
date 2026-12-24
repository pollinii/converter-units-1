package backend

import (
	"fmt"
)

func Physics(formula string, a,b,c float64) (map[string]any,error) {
	var value float64
	var title, equation, explanation, unit string
	switch formula {
	case "speed":
		if c==0{return nil,fmt.Errorf("Время не должно быть равно нулю")}
		title="Скорость"; equation="v = s / t"; value=a/c; unit="м/с"; explanation="Скорость равна пройденному пути, делённому на время."
	case "distance":
		title="Путь"; equation="s = v × t"; value=a*b; unit="м"; explanation="Путь равен скорости, умноженной на время."
	case "force":
		title="Сила"; equation="F = m × a"; value=a*b; unit="Н"; explanation="По второму закону Ньютона сила равна массе, умноженной на ускорение."
	case "density":
		if b==0{return nil,fmt.Errorf("Объём не должен быть равен нулю")}
		title="Плотность"; equation="ρ = m / V"; value=a/b; unit="кг/м³"; explanation="Плотность равна массе, делённой на объём."
	case "work":
		title="Механическая работа"; equation="A = F × s"; value=a*b; unit="Дж"; explanation="Работа постоянной силы вдоль направления движения."
	case "power":
		if b==0{return nil,fmt.Errorf("Время не должно быть равно нулю")}
		title="Мощность"; equation="P = A / t"; value=a/b; unit="Вт"; explanation="Мощность равна работе, выполненной за единицу времени."
	case "pressure":
		if b==0{return nil,fmt.Errorf("Площадь не должна быть равна нулю")}
		title="Давление"; equation="p = F / S"; value=a/b; unit="Па"; explanation="Давление равно силе, действующей перпендикулярно поверхности, делённой на площадь."
	case "kinetic":
		title="Кинетическая энергия"; equation="Eₖ = m × v² / 2"; value=a*b*b/2; unit="Дж"; explanation="Кинетическая энергия зависит от массы и квадрата скорости."
	default: return nil,fmt.Errorf("Неизвестная физическая формула")
	}
	return map[string]any{"title":title,"equation":equation,"result":fmt.Sprintf("%.8g %s",value,unit),"explanation":explanation},nil
}
