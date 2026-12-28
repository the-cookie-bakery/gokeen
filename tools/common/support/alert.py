"""Editable source preview of the camera-facing CellAlert sprite."""
from math import cos, sin, pi
import bpy


def preview(asset, rig):
    source = bpy.data.collections[asset + '_source']
    height = {'keen_skinned': 2.26, 'yorp': 1.86, 'garg': 2.43,
              'robot': 2.44, 'vorticon_elder': 3.04}.get(asset, 2.65)
    mesh = bpy.data.meshes.new('attention')
    obj = bpy.data.objects.new('attention', mesh)
    source.objects.link(obj)
    obj.location.z = height
    verts, faces = [], []

    def polygon(points, depth):
        faces.append(tuple(range(len(verts), len(verts) + len(points))))
        verts.extend((x * .44, -depth, z * .44) for x, z in points)

    for size, depth in [(1, 0), (.84, .005)]:
        polygon([(size * r * cos(i*pi/12), size * r * sin(i*pi/12))
                 for i in range(24) for r in [.67 if i % 2 else .98]], depth)
    polygon([(-.09, -.12), (.09, -.12), (.14, .44), (-.14, .44)], .01)
    polygon([(.11*cos(i*pi/8), -.34+.11*sin(i*pi/8)) for i in range(16)], .01)
    mesh.from_pydata(verts, [], faces)
    for name, rgb in [('ink', (.01, .01, .02)), ('paper', (1, 1, 1)), ('mark', (1, .005, .005))]:
        mat = bpy.data.materials.new(name)
        mat.diffuse_color = (*rgb, 1)
        mesh.materials.append(mat)
    for face, index in zip(mesh.polygons, [0, 1, 2, 2]):
        face.material_index = index
    rig['attention'] = 0.0
    for axis in range(3):
        driver = obj.driver_add('scale', axis).driver
        driver.type = 'AVERAGE'
        var = driver.variables.new()
        var.type = 'SINGLE_PROP'
        var.targets[0].id = rig
        var.targets[0].data_path = '["attention"]'


def key(rig, clip, frames):
    keys = [(0, 0), (3, 1.18), (5, 1), (15, 1), (18, 0)] if clip == 'alert' else [(0, 0)]
    for frame, value in keys:
        rig['attention'] = value
        rig.keyframe_insert(data_path='["attention"]', frame=frame)
