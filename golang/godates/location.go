package godates

import (
	"sync"
	"time"
	_ "time/tzdata" // встраиваем tzdata в бинарь (~450 КБ)
)

var locationCache sync.Map // map[string]*time.Location

// GetLocation возвращает *time.Location для IANA-идентификатора
// (например, "Europe/Moscow", "UTC").
//
// Использует встроенный time/tzdata — работает на scratch/distroless
// образах без системной tzdata. Никогда не возвращает nil:
// для неизвестного имени возвращает time.UTC.
func GetLocation(name string) *time.Location {
	if v, ok := locationCache.Load(name); ok {
		return v.(*time.Location)
	}

	if iana, ok := locationAliases[name]; ok {
		name = iana
	}

	loc, err := time.LoadLocation(name)
	if err != nil {
		loc = time.UTC
	}
	locationCache.Store(name, loc)
	return loc
}

func normalizeLocation(loc any) *time.Location {
	if loc == nil {
		return time.UTC
	}
	switch l := loc.(type) {
	case *time.Location:
		if l == nil {
			return time.UTC
		}
		return l
	case string:
		return GetLocation(l) // GetLocation никогда не возвращает nil
	default:
		return time.UTC
	}
}
