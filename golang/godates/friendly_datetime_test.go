package godates

import (
	"testing"
	"time"
)

func TestFriendlyDateTime(t *testing.T) {
	now := time.Now()

	// Тот же месяц, другой день. Обходим границу месяца.
	var sameMonth time.Time
	if now.Day() == 1 {
		sameMonth = time.Date(now.Year(), now.Month(), 2, 12, 0, 0, 0, now.Location())
	} else {
		sameMonth = time.Date(now.Year(), now.Month(), 1, 12, 0, 0, 0, now.Location())
	}

	// Тот же год, другой месяц. Обходим декабрь.
	var sameYear time.Time
	if now.Month() == time.December {
		sameYear = time.Date(now.Year(), time.November, 15, 12, 0, 0, 0, now.Location())
	} else {
		sameYear = time.Date(now.Year(), now.Month()+1, 15, 12, 0, 0, 0, now.Location())
	}

	otherYear := time.Date(now.Year()-1, time.June, 15, 12, 0, 0, 0, now.Location())

	tests := []struct {
		name string
		t    time.Time
		want string
	}{
		{"сегодня", now, FormatDate("15:04:05", now)},
		// same-month больше не имеет спец-формата — попадает в ту же ветку,
		// что и «тот же год». Тест оставлен как регрессия: он ловит,
		// если кто-то вернёт обратно «02 15:04:05».
		{"тот же месяц, другой день", sameMonth, FormatDate("2 Jan 15:04:05", sameMonth)},
		{"тот же год, другой месяц", sameYear, FormatDate("2 Jan 15:04:05", sameYear)},
		{"другой год", otherYear, FormatDate("2 Jan 2006 15:04:05", otherYear)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FriendlyDateTime(tt.t)
			if got != tt.want {
				t.Errorf("FriendlyDateTime(%v) = %q, want %q",
					tt.t, got, tt.want)
			}
		})
	}
}

func TestFriendlyDateTime_InvalidInput(t *testing.T) {
	// Невалидный вход → "invalid time", без паники.
	tests := []struct {
		name string
		val  any
	}{
		{"nil", nil},
		{"string", "not a time"},
		{"int", 123},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FriendlyDateTime(tt.val); got != "invalid time" {
				t.Errorf("FriendlyDateTime(%T) = %q, want %q",
					tt.val, got, "invalid time")
			}
		})
	}
}

// Регрессия: раньше now := time.Now() брался в зоне сервера,
// а dt.Date() — в зоне dt. При пересечении границы суток между
// зонами «сегодня» определялось неверно.
//
// Проверяем: если dt — это «сейчас» в своей собственной зоне,
// FriendlyDateTime обязан вернуть время (формат «сегодня»),
// а не формат текущего месяца.
func TestFriendlyDateTime_SameZoneToday(t *testing.T) {
	// Тест не зависит от TZ сервера: сравниваем «сейчас» с самим собой.
	got := FriendlyDateTime(time.Now())
	if len(got) != 8 || got[2] != ':' || got[5] != ':' {
		t.Errorf("FriendlyDateTime(now) = %q, want формат HH:MM:SS", got)
	}
}

// Тот же регрессионный тест, но через In(MSK) — dt приходит
// в московской зоне, а сервер может быть в любой.
func TestFriendlyDateTime_MSKToday(t *testing.T) {
	msk := GetLocation("Europe/Moscow")
	now := time.Now().In(msk)

	got := FriendlyDateTime(now)
	if len(got) != 8 || got[2] != ':' || got[5] != ':' {
		t.Errorf("FriendlyDateTime(now.In(MSK)) = %q, want формат HH:MM:SS", got)
	}
}

func TestFriendlyDateTimeIn(t *testing.T) {
	msk := GetLocation("Europe/Moscow")
	// «Сейчас» в MSK, переданное в UTC — типичный кейс из API/БД.
	nowUTC := time.Now().UTC()
	nowMSK := nowUTC.In(msk)

	tests := []struct {
		name string
		loc  any
		want string
	}{
		{"MSK", "Europe/Moscow", nowMSK.Format("15:04:05")},
		{"*time.Location", msk, nowMSK.Format("15:04:05")},
		{"UTC", "UTC", nowUTC.Format("15:04:05")},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FriendlyDateTimeIn(nowUTC, tt.loc)
			if got != tt.want {
				t.Errorf("FriendlyDateTimeIn(%v, %v) = %q, want %q",
					nowUTC, tt.loc, got, tt.want)
			}
		})
	}
}

// normalizeLocation не должен паниковать. На текущий момент код
// паникует на неизвестном типе и nil — тест ловит панику и падает
// с осмысленным сообщением. После фикса (fallback UTC) тест пройдёт.
func TestFriendlyDateTimeIn_NilAndInvalidLoc(t *testing.T) {
	var nilLoc *time.Location

	tests := []struct {
		name string
		loc  any
	}{
		{"untyped nil", nil},
		{"(*time.Location)(nil)", nilLoc},
		{"int", 42},
		{"unsupported struct", struct{}{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("FriendlyDateTimeIn(_, %T) паникует: %v — "+
						"normalizeLocation должен возвращать UTC", tt.loc, r)
				}
			}()

			got := FriendlyDateTimeIn(time.Now(), tt.loc)
			if got == "" || got == "invalid time" {
				t.Errorf("FriendlyDateTimeIn(_, %T) = %q, want осмысленное время",
					tt.loc, got)
			}
		})
	}
}

// Проверка на конкретную границу суток: момент «00:00 MSK сегодня».
// Если сервер в UTC и граница пройдена, старый код отдавал бы
// формат текущего месяца вместо HH:MM:SS.
//
// После фикса (now := time.Now().In(dt.Location())) это всегда
// возвращает "00:00:00".
func TestFriendlyDateTimeIn_MSKMidnightBoundary(t *testing.T) {
	msk := GetLocation("Europe/Moscow")
	mskNow := time.Now().In(msk)

	// Сегодняшняя полночь в MSK, переданная как UTC.
	midnightMSK := time.Date(mskNow.Year(), mskNow.Month(), mskNow.Day(),
		0, 0, 0, 0, msk)

	got := FriendlyDateTimeIn(midnightMSK.UTC(), "Europe/Moscow")
	want := "00:00:00"

	if got != want {
		t.Errorf("FriendlyDateTimeIn(midnightMSK.UTC(), MSK) = %q, want %q — "+
			"вероятно, now не приводится к зоне dt", got, want)
	}
}
