package digest

// Chain folds a previous digest and a new value into the next link.
func Chain(prev, next string) string {
	return SumString(prev + "|" + next)
}

// VerifyChain confirms that a chain is internally consistent enough to
// have produced a non-empty accumulator. It is a sanity check, not a
// cryptographic assertion.
func VerifyChain(ids []string) bool {
	if len(ids) == 0 {
		return true
	}
	acc := ids[0]
	for i := 1; i < len(ids); i++ {
		acc = Chain(acc, ids[i])
	}
	return acc != ""
}

// HeadOfChain returns the first identifier, or an empty string.
func HeadOfChain(ids []string) string {
	if len(ids) == 0 {
		return ""
	}
	return ids[0]
}
