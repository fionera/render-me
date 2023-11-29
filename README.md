```shell
read -d '' PYTHON_EXPR << EOF
import bpy;
scene = bpy.data.scenes.get("Scene")
scene.render.use_persistent_data = True
scene.render.use_render_cache = True

scene.cycles.use_auto_tile = True

scene.cycles.denoiser = "OPTIX"
scene.cycles.debug_use_compact_bvh = False
scene.cycles.debug_use_hair_bvh = True
scene.cycles.debug_use_spatial_splits = True

scene.render.resolution_y = 2160
scene.render.resolution_x = 3840
scene.render.resolution_percentage = 100

EOF

render() {
  blender --python-expr "${PYTHON_EXPR:-}" $1 -F PNG -b -x 1 -o 'out/######' -f $2 -- --cycles-device OPTIX 
}

# render file.blend 1..100
```

```
wget https://dl.min.io/client/mc/release/linux-amd64/mcli_20231120163059.0.0_amd64.deb
dpkg -i mcli_20231120163059.0.0_amd64.deb


wget https://downloads.rclone.org/v1.65.0/rclone-v1.65.0-linux-amd64.deb
dpkg -i rclone-v1.65.0-linux-amd64.deb
mkdir -p .config/rclone

cat > .config/rclone/rclone.conf
[s3]
type = s3
provider = Minio
access_key_id = 
secret_access_key = 
endpoint = 
region = us-east-1
location_constraint =
server_side_encryption =

NAME="FOOO"
./rclone watch ./out/ "s3:foo/$NAME/" -vvv --retries 1

wget -O file.blend ""




./rclone copy "s3:foo/$NAME.blend" file.blend --progress


read -d '' PYTHON_EXPR << EOF
import bpy;
scene = bpy.data.scenes.get("Scene")
scene.render.use_persistent_data = True
scene.render.use_render_cache = True

scene.cycles.use_auto_tile = True

scene.cycles.denoiser = "OPTIX"
scene.cycles.debug_use_compact_bvh = False
scene.cycles.debug_use_hair_bvh = True
scene.cycles.debug_use_spatial_splits = True

scene.render.resolution_y = 2160
scene.render.resolution_x = 3840
scene.render.resolution_percentage = 100

EOF

tmux new-session -d -s sess
tmux set -g pane-border-status bottom
tmux set -g pane-border-format "#{pane_index} #{pane_current_command} #T"

tmux rename-window -t sess:0 'main'
tmux splitw -v -t sess:0.0
tmux splitw -h -t sess:0.1

# required; otherwise pane numbering is bs
tmux select-pane -t sess:0.0
tmux send-keys -t sess:0.0 'printf '\033]2;%s\033\\' '$NAME'; blender --python-expr "${PYTHON_EXPR:-}" file.blend -F PNG -b -x 1 -o 'out/######' -f $RANGE -- --cycles-device OPTIX' Enter
tmux send-keys -t sess:0.1 'printf '\033]2;%s\033\\' '$NAME'; ./rclone watch ./out/ "s3:foo/$NAME/" -vvv --retries 3' Enter
tmux send-keys -t sess:0.2 'watch -n1 nvidia-smi' Enter
```


---

Check for `/usr/lib/x86_64-linux-gnu/libnvoptix.so.1`
Check for 525.125.06


# Design
## Storage
- S3
- One Bucket
- Configuration based on tags?

Directory Structure:
```yaml
root:
  - <NAME>.blend
  - <NAME>/000001.<EXT> 
  - <NAME>/000002.<EXT> 
  - <NAME>/000003.<EXT>
```


https://github.com/renamedquery/blender-multi-instance-rendering/blob/main/spawner.py

```python
import bpy

scene = bpy.context.scene
scene.cycles.device = 'GPU'
prefs = bpy.context.preferences
prefs.addons['cycles'].preferences.get_devices()
cprefs = prefs.addons['cycles'].preferences
cprefs.compute_device_type = 'OptiX'
for device in cprefs.devices:
    device.use = (device.type != 'CPU')
```

```bash

/data/render/foo/bla/%06d.png/*/part.1
ffmpeg -framerate 50 -i /data/render/foo/bla/%06d.png/*/part.1 -c:v libx264 output.mp4




mkdir -p /Exports/ && ./render rclone copy "s3:foo/bar.mp4" /Exports/ -vvv
c

```

