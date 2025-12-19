package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	// TODO: добавить методы
	Parse(string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	// TODO: реализовать функцию

	for _, v := range dataset {
		err := dp.Parse(v)

		if err != nil {
			log.Print(err)
		} else {
			input, err := dp.ActionInfo()

			if err == nil {
				fmt.Println(input)
			} else {
				fmt.Println(err)
			}
		}
	}
}
