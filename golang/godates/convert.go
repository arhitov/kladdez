package godates

import "time"

// toTime приводит any к time.Time.
func toTime(date any) (time.Time, bool) {
	if date == nil {
		return time.Time{}, false
	}

	switch v := date.(type) {
	case time.Time:
		return v, true
	case *time.Time:
		if v == nil {
			return time.Time{}, false
		}
		return *v, true
	case Date:
		return v.Time, true
	case *Date:
		if v == nil {
			return time.Time{}, false
		}
		return v.Time, true
	case Time:
		return v.Time, true
	case *Time:
		if v == nil {
			return time.Time{}, false
		}
		return v.Time, true
	default:
		return time.Time{}, false
	}
}
