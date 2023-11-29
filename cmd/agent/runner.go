package main

import (
	"os/exec"
)

type Runner struct {
}

func (r *Runner) Exec() {
	var args []string
	args = append(args, "--python", "./blend_script.py")
	args = append(args, "file.blend")
	args = append(args, "-F", "PNG")
	args = append(args, "-b")
	args = append(args, "-x", "1")
	args = append(args, "-o", "out/######")

	if false {
		args = append(args, "-f", "1..100")
	} else {
		args = append(args, "-a")
	}

	args = append(args, "--")
	args = append(args, "--cycles-device", "OPTIX")

	_ = exec.Command("blender", args...)

}
