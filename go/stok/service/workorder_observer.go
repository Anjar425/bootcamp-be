package service

func statusAfterUpdate(oldStatus, newStatus, oldDate, newDate *string, oldTech, newTech *int) *string {
	if oldStatus != nil && *oldStatus == "SELESAI" {
		return newStatus
	}

	scheduleChanged := !sameStr(oldDate, newDate) || !sameInt(oldTech, newTech)
	statusChanged := !sameStr(oldStatus, newStatus)

	if scheduleChanged && !statusChanged {
		s := "BARU"
		return &s
	}
	return newStatus
}

func sameStr(a, b *string) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func sameInt(a, b *int) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}