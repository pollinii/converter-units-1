package backend

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

func Math(kind string, a, b, c float64, expression string) (map[string]any, error) {
	switch kind {
	case "linear":
		if a == 0 { return nil, fmt.Errorf("Коэффициент a не должен быть равен нулю") }
		x := -b/a
		return map[string]any{"title":"Линейное уравнение","equation":fmt.Sprintf("%.4g·x + %.4g = 0", a, b),"result":fmt.Sprintf("x = %.8g", x),"explanation":"Переносим свободный член вправо и делим обе части на коэффициент при x."}, nil
	case "quadratic":
		if a == 0 { return nil, fmt.Errorf("Для квадратного уравнения a не может быть равен нулю") }
		d := b*b-4*a*c
		if d < 0 { return map[string]any{"title":"Квадратное уравнение","equation":fmt.Sprintf("%.4g·x² + %.4g·x + %.4g = 0",a,b,c),"result":"Действительных корней нет","explanation":fmt.Sprintf("Дискриминант D = %.8g меньше нуля.",d)}, nil }
		x1, x2 := (-b+math.Sqrt(d))/(2*a), (-b-math.Sqrt(d))/(2*a)
		return map[string]any{"title":"Квадратное уравнение","equation":fmt.Sprintf("%.4g·x² + %.4g·x + %.4g = 0",a,b,c),"result":fmt.Sprintf("x₁ = %.8g; x₂ = %.8g",x1,x2),"explanation":fmt.Sprintf("D = b² − 4ac = %.8g. Используем формулу корней.",d)}, nil
	case "percent":
		return map[string]any{"title":"Процент","equation":fmt.Sprintf("%.4g%% от %.4g",b,a),"result":fmt.Sprintf("%.8g",a*b/100),"explanation":"Умножаем число на процент и делим на 100."}, nil
	case "sqrt":
		if a < 0 { return nil, fmt.Errorf("Нельзя извлечь действительный квадратный корень из отрицательного числа") }
		return map[string]any{"title":"Квадратный корень","equation":fmt.Sprintf("√%.8g",a),"result":fmt.Sprintf("%.8g",math.Sqrt(a)),"explanation":"Ищем число, квадрат которого равен исходному."}, nil
	case "expression":
		v, err := evalExpression(expression); if err != nil { return nil, err }
		return map[string]any{"title":"Вычисление выражения","equation":expression,"result":strconv.FormatFloat(v,'g',12,64),"explanation":"Выражение вычислено с учётом порядка математических операций."}, nil
	default: return nil, fmt.Errorf("Неизвестный тип задачи")
	}
}

type parser struct { s string; i int }
func evalExpression(s string) (float64,error) {
	p:=&parser{s:strings.ReplaceAll(s," ","")}
	v,err:=p.expr(); if err!=nil{return 0,err}
	if p.i<len(p.s){return 0,fmt.Errorf("Не удалось разобрать выражение возле %q",p.s[p.i:])}
	if math.IsNaN(v)||math.IsInf(v,0){return 0,fmt.Errorf("Результат не является конечным числом")}
	return v,nil
}
func(p *parser) expr()(float64,error){
	v,e:=p.term();if e!=nil{return 0,e}
	for p.i<len(p.s)&&(p.s[p.i]=='+'||p.s[p.i]=='-'){op:=p.s[p.i];p.i++;r,er:=p.term();if er!=nil{return 0,er};if op=='+'{v+=r}else{v-=r}}
	return v,nil
}
func(p *parser) term()(float64,error){
	v,e:=p.factor();if e!=nil{return 0,e}
	for p.i<len(p.s)&&(p.s[p.i]=='*'||p.s[p.i]=='/'){op:=p.s[p.i];p.i++;r,er:=p.factor();if er!=nil{return 0,er};if op=='/'&&r==0{return 0,fmt.Errorf("Деление на ноль")};if op=='*'{v*=r}else{v/=r}}
	return v,nil
}
func(p *parser) factor()(float64,error){
	if p.i>=len(p.s){return 0,fmt.Errorf("Ожидалось число")}
	if p.s[p.i]=='+'||p.s[p.i]=='-'{op:=p.s[p.i];p.i++;v,e:=p.factor();if op=='-'{v=-v};return v,e}
	if p.s[p.i]=='(' {p.i++;v,e:=p.expr();if e!=nil{return 0,e};if p.i>=len(p.s)||p.s[p.i]!=')'{return 0,fmt.Errorf("Не закрыта скобка")};p.i++;return v,nil}
	start:=p.i
	for p.i<len(p.s)&&((p.s[p.i]>='0'&&p.s[p.i]<='9')||p.s[p.i]=='.'){p.i++}
	if start==p.i{return 0,fmt.Errorf("Недопустимый символ: %c",p.s[p.i])}
	return strconv.ParseFloat(p.s[start:p.i],64)
}
