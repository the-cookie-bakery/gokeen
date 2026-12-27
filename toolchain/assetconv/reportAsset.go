package main

type reportAsset struct {
	ID        string `json:"id"`
	Source    string `json:"source"`
	Meshes    int    `json:"meshes"`
	Vertices  int    `json:"vertices"`
	Triangles int    `json:"triangles"`
	Materials int    `json:"materials"`
	Textures  int    `json:"textures"`
}
