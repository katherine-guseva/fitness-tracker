package actioninfo

import (
	"errors"
	"fmt"
	"log"
)

type DataParser interface {
	Parse(datastring string) (err error)
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	if len(dataset) == 0 {
		err := errors.New("dataset is empty")
		log.Println(err)
	}
	for _, v := range dataset {
		err := dp.Parse(v)
		if err != nil {
			log.Println(err)
			continue
		}
		result, err := dp.ActionInfo()
		if err != nil {
			log.Print(err)
		} else {
			fmt.Println(result)
		}
	}

}
