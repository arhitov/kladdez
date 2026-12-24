package godates

import "time"

func DateParse(data string) Date {
	date, _ := time.Parse("2006-01-02", data)
	return Date{date}
}
