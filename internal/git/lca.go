package git

type commit struct {
	parent *commit
}

// returns how many parents up a and b are from their LCA
// If they do not have an LCA, returns -1, -1
func offsets(a, b *commit) (int, int) {
	if a == nil || b == nil {
		return -1, -1
	}

	aAncestors := map[*commit]int{a: 0}
	bAncestors := map[*commit]int{b: 0}

	aTracker, bTracker := a, b
	aDepth, bDepth := 0, 0
	aDone, bDone := false, false

	for {
		// check whether either tracker has reached a known ancestor
		if d, ok := bAncestors[aTracker]; ok {
			return aDepth, d
		}
		if d, ok := aAncestors[bTracker]; ok {
			return d, bDepth
		}

		// advance a upward one generation
		if !aDone {
			aTracker = aTracker.parent
			if aTracker == nil {
				aDone = true
			} else {
				aDepth++
				aAncestors[aTracker] = aDepth
			}
		}

		// advance b upward one generation
		if !bDone {
			bTracker = bTracker.parent
			if bTracker == nil {
				bDone = true
			} else {
				bDepth++
				bAncestors[bTracker] = bDepth
			}
		}

		// if both reached root with no intersection, no LCA exists
		if aDone && bDone {
			return -1, -1
		}
	}
}
