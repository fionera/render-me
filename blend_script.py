import bpy;
scene = bpy.data.scenes.get("Scene")
scene.render.use_persistent_data = True
scene.render.use_render_cache = True

scene.cycles.use_auto_tile = True

scene.cycles.denoiser = "OPENIMAGEDENOISE"
scene.cycles.debug_use_compact_bvh = False
scene.cycles.debug_use_hair_bvh = True
scene.cycles.debug_use_spatial_splits = True

scene.render.resolution_x = 3840
scene.render.resolution_y = 2160
scene.render.resolution_percentage = 100

