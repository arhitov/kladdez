package godates

import (
	"time"
)

// locationAliases — короткие имена → IANA-идентификаторы.
// Нужна только если снаружи приходят аббревиатуры; во всех
// остальных случаях передавайте IANA-имя напрямую.
var locationAliases = map[string]string{
	"MSK": "Europe/Moscow",
}

// monthsGenitive — родительный падеж: «5 января 2024».
var monthsGenitive = map[time.Month]string{
	time.January:   "января",
	time.February:  "февраля",
	time.March:     "марта",
	time.April:     "апреля",
	time.May:       "мая",
	time.June:      "июня",
	time.July:      "июля",
	time.August:    "августа",
	time.September: "сентября",
	time.October:   "октября",
	time.November:  "ноября",
	time.December:  "декабря",
}

// monthsNominative — именительный падеж: «январь 2024».
// Полезно для заголовков, выпадающих списков, «месяц: январь».
var monthsNominative = map[time.Month]string{
	time.January:   "январь",
	time.February:  "февраль",
	time.March:     "март",
	time.April:     "апрель",
	time.May:       "май",
	time.June:      "июнь",
	time.July:      "июль",
	time.August:    "август",
	time.September: "сентябрь",
	time.October:   "октябрь",
	time.November:  "ноябрь",
	time.December:  "декабрь",
}
