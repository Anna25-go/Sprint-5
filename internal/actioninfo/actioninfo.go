package actioninfo

import (
	"log"
)

type DataParser interface {
	Parse(string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) []string {
	var results []string
	for _, data := range dataset {
		err := dp.Parse(data)
		if err != nil {
			log.Println(err)
			continue
		}
		result, err := dp.ActionInfo()
		if err != nil {
			log.Println(err)
			continue
		}
		results = append(results, result)
	}
	return results
}
