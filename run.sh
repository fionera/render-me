#!/usr/bin/env bash
set -xe

NAME="$1"
RANGE="$2"

RANGE_EXPR="-f ${RANGE:-}"
if [[ -z $RANGE ]]; then
  RANGE_EXPR="-a"
fi

mkdir -p .config/rclone out
cat > .config/rclone/rclone.conf << EOF
[s3]
type = s3
provider = Minio
access_key_id =
secret_access_key =
endpoint =
region = us-east-1
location_constraint =
server_side_encryption =
EOF

if [[ -z $NAME ]]; then
  exit 1
fi

./render rclone copyto "s3:$NAME.blend" file.blend --progress

cat > blend_script.py << EOF
import bpy;
scene = bpy.data.scenes.get("Scene")
scene.render.use_persistent_data = True
scene.render.use_render_cache = True

scene.cycles.use_auto_tile = True

scene.cycles.denoiser = "OPENIMAGEDENOISE"
scene.cycles.debug_use_compact_bvh = False
scene.cycles.debug_use_hair_bvh = True
scene.cycles.debug_use_spatial_splits = True

EOF
#scene.render.resolution_x = 3840
#scene.render.resolution_y = 1634
#scene.render.resolution_percentage = 100

tmux new-session -d -s sess
tmux set -g pane-border-status top
tmux set -g pane-border-format "#T: #{pane_current_command}"

tmux rename-window -t sess:0 'main'
tmux splitw -v -t sess:0.0
tmux splitw -h -t sess:0.1
tmux send-keys -t sess:0.0 "printf '\033]2;%s\033\\' '$NAME'" Enter
tmux send-keys -t sess:0.1 "printf '\033]2;%s\033\\' '$NAME'" Enter
tmux send-keys -t sess:0.2 "printf '\033]2;%s\033\\' '$NAME'" Enter

# required; otherwise pane numbering is bs
tmux select-pane -t sess:0.0
tmux send-keys -t sess:0.0 "blender file.blend --python ./blend_script.py -F PNG -b -x 1 -o 'out/####' $RANGE_EXPR -- --cycles-device OPTIX && until [ -z "$(ls -A out/)" ]; do echo 'Waiting for upload to complete...'; sleep 1; done; sleep 60 && tmux kill-session" Enter

tmux send-keys -t sess:0.1 "./render rclone watch ./out/ \"s3:$NAME/\" -vvv --retries 3" Enter

tmux send-keys -t sess:0.2 'watch -n1 nvidia-smi' Enter

tmux attach
