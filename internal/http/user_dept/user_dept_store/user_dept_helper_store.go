package userdeptstore

// ============================================================
// HELPER: DEFAULT FALSE
// ============================================================

func boolValue(value *bool) bool {
	if value == nil {
		return false
	}

	return *value
}
