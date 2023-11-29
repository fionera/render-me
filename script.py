import bpy
import json
import socket

s = socket.socket(socket.AF_UNIX, socket.SOCK_STREAM)
s.connect("/tmp/info.sock")


def send(action, scene):
    data = {
        'action': f'render_{action}',
        'frame_current': scene.frame_current,
        'frame_start': scene.frame_start,
        'frame_end': scene.frame_end,
        'filepath': scene.render.filepath,
        'file_extension': scene.render.file_extension,
        'blend_filepath': bpy.data.filepath,
    }
    v = (json.dumps(data) + "\n").encode()
    s.sendall(v)


def render_pre(scene):
    send('pre', scene)


def render_post(scene):
    send('post', scene)


def render_complete(scene):
    send('complete', scene)


def render_write(scene):
    send('write', scene)


def render_cancel(scene):
    send('cancel', scene)


bpy.app.handlers.render_pre.clear()
bpy.app.handlers.render_post.clear()
bpy.app.handlers.render_stats.clear()
bpy.app.handlers.render_complete.clear()
bpy.app.handlers.render_write.clear()
bpy.app.handlers.render_cancel.clear()

bpy.app.handlers.render_pre.append(render_pre)
bpy.app.handlers.render_post.append(render_post)
bpy.app.handlers.render_complete.append(render_complete)
bpy.app.handlers.render_write.append(render_write)
bpy.app.handlers.render_cancel.append(render_cancel)
