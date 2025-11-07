package personaldata

import (
	"fmt"
	"strings"
)

type Personal struct {
	Name   string
	Weight float64
	Height float64
}

func (p Personal) Print() {
	var result []string
	result = append(result, fmt.Sprintf("Имя: %s", p.Name))
	result = append(result, fmt.Sprintf("Вес: %0.2f кг.", p.Weight))
	result = append(result, fmt.Sprintf("Рост: %0.2f м.", p.Height))

	fmt.Println(strings.Join(result, "\n"))
}
