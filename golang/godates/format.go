package godates

import (
	"strings"
	"time"
)

func FormatDateIn(format string, date any, loc any) string {
	dt, ok := toTime(date)
	if !ok {
		return "invalid time"
	}
	return FormatDate(format, dt.In(normalizeLocation(loc)))
}

// FormatDate форматирует дату с русским названием месяца.
//
// В строке формата поддерживаются токены:
//   - "January" и "Jan" — название месяца в родительном падеже
//     («января»). Оба варианта эквивалентны; "January" —
//     семантически корректнее (полное название), "Jan" оставлен
//     для обратной совместимости.
//
// Остальные токены обрабатываются стандартным time.Format.
// Для nil, typed nil и неподдерживаемых типов возвращается "".
func FormatDate(format string, date any) string {
	dt, ok := toTime(date)
	if !ok {
		return "invalid time"
	}

	// Подставляем название месяца конкретной даты.
	// Порядок важен: сначала длинный токен "January", потом "Jan",
	// иначе "January" будет поглощён "Jan" и превратится в «январяuary».
	if name, ok := monthsGenitive[dt.Month()]; ok {
		format = strings.ReplaceAll(format, "January", name)
		format = strings.ReplaceAll(format, "Jan", name)
	}

	return dt.Format(format)
}

func FriendlyDateTimeIn(date any, loc any) string {
	dt, ok := toTime(date)
	if !ok {
		return "invalid time"
	}
	return FriendlyDateTime(dt.In(normalizeLocation(loc)))
}

func FriendlyDateTime(date any) string {
	dt, ok := toTime(date)
	if !ok {
		return "invalid time"
	}

	// Сравниваем даты в одной зоне — зоне dt.
	// Если вызывающий передал dt.In(MSK), то now тоже будет в MSK,
	// поэтому «сегодня» определяется по московским суткам, а не по локальным сервера.
	loc := dt.Location()
	now := time.Now().In(loc)

	ty, tm, td := dt.Date()
	ny, nm, nd := now.Date()

	switch {
	case ty == ny && tm == nm && td == nd:
		return FormatDate("15:04:05", dt)
	//case ty == ny && tm == nm:
	//	return FormatDate("2 Jan 15:04:05", dt)
	case ty == ny:
		return FormatDate("2 Jan 15:04:05", dt) // или "02.01 15:04:05"
	default:
		return FormatDate("2 Jan 2006 15:04:05", dt) // или "02.01.2006 15:04:05"
	}
}
