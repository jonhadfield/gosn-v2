package session

// SelectDefaultItemsKey picks the session items key that should encrypt new
// items, matching Standard Notes FindDefaultItemsKey behaviour:
//  1. the sole key, when only one exists
//  2. otherwise a key with isDefault set
//  3. otherwise the most recently updated key
func SelectDefaultItemsKey(keys []SessionItemsKey) (SessionItemsKey, bool) {
	if len(keys) == 0 {
		return SessionItemsKey{}, false
	}

	if len(keys) == 1 {
		return keys[0], true
	}

	var defaults []SessionItemsKey
	for _, key := range keys {
		if key.Default {
			defaults = append(defaults, key)
		}
	}

	switch len(defaults) {
	case 1:
		return defaults[0], true
	case 0:
		// fall through to most recently updated
	default:
		// Multiple defaults: prefer the most recently updated among them.
		best := defaults[0]
		for _, key := range defaults[1:] {
			if key.UpdatedAtTimestamp > best.UpdatedAtTimestamp {
				best = key
			}
		}
		return best, true
	}

	best := keys[0]
	for _, key := range keys[1:] {
		if key.UpdatedAtTimestamp > best.UpdatedAtTimestamp {
			best = key
		}
	}

	return best, true
}

// MergeSessionItemsKeys unions existing and incoming keys by UUID, keeping the
// newer UpdatedAtTimestamp when both sides share a key.
func MergeSessionItemsKeys(existing, incoming []SessionItemsKey) []SessionItemsKey {
	out := make([]SessionItemsKey, 0, len(existing)+len(incoming))
	holding := make([]SessionItemsKey, 0, len(existing))

	for _, s := range existing {
		found := false
		for _, a := range incoming {
			if a.UUID != s.UUID {
				continue
			}
			found = true
			if a.UpdatedAtTimestamp > s.UpdatedAtTimestamp {
				holding = append(holding, a)
			} else {
				holding = append(holding, s)
			}
			break
		}
		if !found {
			holding = append(holding, s)
		}
	}

	out = append(out, holding...)

	for _, a := range incoming {
		found := false
		for _, n := range holding {
			if a.UUID == n.UUID {
				found = true
				break
			}
		}
		if !found {
			out = append(out, a)
		}
	}

	return out
}
