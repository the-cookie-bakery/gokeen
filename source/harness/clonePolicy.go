package harness

func clonePolicy(policy Policy) Policy {

	policy.AllowReadTools = append([]string(nil), policy.AllowReadTools...)
	policy.AllowWriteKinds = append([]string(nil), policy.AllowWriteKinds...)
	return policy

}
