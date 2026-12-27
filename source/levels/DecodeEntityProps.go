package levels

// DecodeEntityProps strictly decodes an entity's properties into the requested
// property struct type.
func DecodeEntityProps[T any](spec EntitySpec) (T, error) {

	var props T
	err := decodeStrict(spec.Properties, &props)
	return props, err

}
