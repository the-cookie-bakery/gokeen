package harness

func resolveRevision(call_revision, argument_revision *Revision) (*Revision, *Rejection) {

	if (call_revision == nil || argument_revision == nil) || *call_revision == *argument_revision {

		if call_revision == nil {
			return argument_revision, nil
		} else {
			return call_revision, nil

		}
	} else {
		return nil, reject("revision_conflict", "call and argument expected_revision values differ")
	}

}
