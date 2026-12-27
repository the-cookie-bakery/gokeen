package assets

type AlphaMode uint8

func (m AlphaMode) valid() bool {
	return m <= AlphaBlend
}
