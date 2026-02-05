package actioninfo

import (
	"log"
)

type DataParser interface {
	Parse(datastring string) error
	ActionInfo() (string, error)
	// TODO: добавить методы
}

func Info(dataset []string, dp DataParser) {
	// TODO: реализовать функцию
	for _, data := range dataset {
		err := dp.Parse(data)
		if err != nil {
			log.Println("Ошибка парсинга")
			continue
		}

		info, err := dp.ActionInfo()
		if err != nil {
			log.Printf("Ошибка формирования информации: %v", err)
			continue
		}

		println(info)
		println()
	}
}
