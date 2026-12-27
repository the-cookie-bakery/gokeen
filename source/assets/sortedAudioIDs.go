package assets

import "sort"

func sortedAudioIDs(m map[AudioClipID]AudioClip) []AudioClipID {

	ids := make([]AudioClipID, 0, len(m))
	for id := range m {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids

}
