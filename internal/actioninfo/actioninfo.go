package actioninfo

import "fmt"

type DataParser interface {
	Parse(datastring string) (err error)
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	for _, data := range dataset {
		err := dp.Parse(data)
		if err != nil {
			fmt.Println("parsing error:", err)
		} else {
			info, err := dp.ActionInfo()
			if err != nil {
				fmt.Println("information output error:", err)

			} else {
				fmt.Println(info)
			}
		}
	}
}
