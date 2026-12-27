package assets

type BlendMode uint8

func (m BlendMode) valid() bool {
	return m <= BlendMultiply2
}
