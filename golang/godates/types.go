package godates

import "time"

type Date struct {
	time.Time
}

type Time struct {
	time.Time
}

func (cd *Date) UnmarshalJSON(data []byte) error {
	// Убираем кавычки
	str := string(data[1 : len(data)-1])

	if str == "" {
		cd.Time = time.Date(0001, 1, 1, 0, 0, 0, 0, time.UTC)
		return nil
	}

	// Парсим дату в формате "YYYY.MM.DD"
	t, err := time.Parse("2006.01.02", str)
	if err != nil {
		return err
	}

	cd.Time = t
	return nil
}

func (cd *Time) UnmarshalJSON(data []byte) error {
	// Убираем кавычки
	str := string(data[1 : len(data)-1])

	if str == "" {
		cd.Time = time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC)
		return nil
	}

	// Парсим дату в формате "YYYY.MM.DD"

	// Пробуем разные форматы в порядке приоритета
	formats := []string{
		"2006.01.02 15:04:05", // если добавите время с секундами
		"2006.01.02 15:04",    // если добавите время без секунд
		"2006.01.02",          // ваш текущий формат
		time.RFC3339,          // стандартный формат
	}

	for _, format := range formats {
		t, err := time.Parse(format, str)
		if err == nil {
			cd.Time = t
			return nil
		}
	}

	return nil
}
