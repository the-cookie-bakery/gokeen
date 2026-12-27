package blenderasset

type Audit struct {
	SceneNames            []string      `json:"scene_names"`
	ActiveScene           string        `json:"active_scene"`
	BlendFilePath         string        `json:"blend_file_path"`
	LinkedLibraries       []string      `json:"linked_libraries"`
	UnitSystem            string        `json:"unit_system"`
	UnitScale             float64       `json:"unit_scale"`
	FPS                   float64       `json:"fps"`
	CollectionNames       []string      `json:"collection_names"`
	ExportCollection      string        `json:"export_collection"`
	ExportCollectionFound bool          `json:"export_collection_found"`
	ExportObjects         []AuditObject `json:"export_objects"`
	AllObjectNames        []string      `json:"all_object_names"`
	ActionNames           []string      `json:"action_names"`
	MaterialNames         []string      `json:"material_names"`
	ImageNames            []string      `json:"image_names"`
	TextNames             []string      `json:"text_names"`
	AnimationClipNames    []string      `json:"animation_clip_names"`
}
