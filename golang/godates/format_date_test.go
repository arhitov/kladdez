package godates

import (
	"testing"
	"time"
)

func TestFormatDate_Formats(t *testing.T) {
	d := time.Date(2024, time.March, 5, 14, 7, 9, 0, time.UTC)

	tests := []struct {
		name   string
		format string
		want   string
	}{
		{
			name:   "русский месяц через Jan",
			format: "2 Jan 2006",
			want:   "5 марта 2024",
		},
		{
			name:   "русский месяц через January",
			format: "2 January 2006",
			want:   "5 марта 2024",
		},
		{
			name:   "только Jan",
			format: "Jan",
			want:   "марта",
		},
		{
			name:   "без токенов месяца — формат не меняется",
			format: "2006-01-02 15:04:05",
			want:   "2024-03-05 14:07:09",
		},
		{
			name:   "пустой формат с валидной датой",
			format: "",
			want:   "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FormatDate(tt.format, d)
			if got != tt.want {
				t.Errorf("FormatDate(%q, %v) = %q, want %q",
					tt.format, d, got, tt.want)
			}
		})
	}
}

func TestFormatDate_AllMonths(t *testing.T) {
	want := []string{
		"января", "февраля", "марта", "апреля", "мая", "июня",
		"июля", "августа", "сентября", "октября", "ноября", "декабря",
	}
	for i, expected := range want {
		month := time.Month(i + 1)
		d := time.Date(2024, month, 1, 0, 0, 0, 0, time.UTC)
		if got := FormatDate("Jan", d); got != expected {
			t.Errorf("month %d: FormatDate(\"Jan\") = %q, want %q",
				month, got, expected)
		}
	}
}

func TestFormatDate_InvalidInput(t *testing.T) {
	// После изменения поведения: невалидный вход → "invalid time".
	const want = "invalid time"

	tests := []struct {
		name string
		val  any
	}{
		{"untyped nil", nil},
		{"string", "2024-03-05"},
		{"int", 42},
		{"struct", struct{}{}},
		{"slice", []int{1, 2, 3}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FormatDate("2 Jan 2006", tt.val); got != want {
				t.Errorf("FormatDate(_, %T) = %q, want %q", tt.val, got, want)
			}
		})
	}
}

func TestFormatDate_NilPointers(t *testing.T) {
	// Регрессия на панику: typed nil теперь → "invalid time",
	// не panic при разыменовании.
	const want = "invalid time"

	var (
		tp  *time.Time
		tdp *Date
		tpp *Time
	)

	tests := []struct {
		name string
		val  any
	}{
		{"(*time.Time)(nil)", tp},
		{"(*types.Date)(nil)", tdp},
		{"(*types.Time)(nil)", tpp},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("FormatDate паникует на %T: %v", tt.val, r)
				}
			}()
			if got := FormatDate("2006-01-02", tt.val); got != want {
				t.Errorf("FormatDate(_, %T) = %q, want %q", tt.val, got, want)
			}
		})
	}
}

func TestFormatDate_SupportedTypes(t *testing.T) {
	d := time.Date(2024, time.March, 5, 14, 7, 9, 0, time.UTC)
	want := "5 марта 2024"

	td := Date{Time: d}
	tp := Time{Time: d}

	tests := []struct {
		name string
		val  any
	}{
		{"time.Time", d},
		{"*time.Time", &d},
		{"types.Date", td},
		{"*types.Date", &td},
		{"types.Time", tp},
		{"*types.Time", &tp},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FormatDate("2 Jan 2006", tt.val); got != want {
				t.Errorf("FormatDate(_, %T) = %q, want %q",
					tt.val, got, want)
			}
		})
	}
}

// ReplaceAll: оба вхождения Jan и January заменяются.
// Ранее Replace(..., 1) оставлял второе вхождение как есть —
// это фиксировало старое поведение.
func TestFormatDate_AllJanReplaced(t *testing.T) {
	d := time.Date(2024, time.March, 5, 0, 0, 0, 0, time.UTC)

	got := FormatDate("Jan-Jan", d)
	want := "марта-марта"
	if got != want {
		t.Errorf("FormatDate(\"Jan-Jan\") = %q, want %q", got, want)
	}
}

// Порядок замен: "January" должен подставляться до "Jan",
// иначе "January" превратится в "мартаuary".
func TestFormatDate_JanuaryTokenOrder(t *testing.T) {
	d := time.Date(2024, time.March, 5, 0, 0, 0, 0, time.UTC)

	got := FormatDate("January", d)
	want := "марта"
	if got != want {
		t.Errorf("FormatDate(\"January\") = %q, want %q — "+
			"вероятно, Jan заменился раньше January", got, want)
	}
}

func TestFormatDateIn(t *testing.T) {
	msk := GetLocation("Europe/Moscow")
	// 2024-03-05 12:00 UTC → 15:00 MSK
	utc := time.Date(2024, time.March, 5, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name   string
		format string
		loc    any
		want   string
	}{
		{
			name:   "format с русским месяцем в MSK",
			format: "2 Jan 2006 15:04",
			loc:    "Europe/Moscow",
			want:   "5 марта 2024 15:00",
		},
		{
			name:   "loc как *time.Location",
			format: "15:04",
			loc:    msk,
			want:   "15:00",
		},
		{
			name:   "nil loc → UTC",
			format: "15:04",
			loc:    nil,
			want:   "12:00",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FormatDateIn(tt.format, utc, tt.loc)
			if got != tt.want {
				t.Errorf("FormatDateIn(%q, %v, %v) = %q, want %q",
					tt.format, utc, tt.loc, got, tt.want)
			}
		})
	}
}

func TestFormatDateIn_InvalidInput(t *testing.T) {
	// Невалидная дата → "invalid time", даже если loc валиден.
	if got := FormatDateIn("2006-01-02", nil, "UTC"); got != "invalid time" {
		t.Errorf("FormatDateIn(nil date) = %q, want %q", got, "invalid time")
	}
}
