package blender

import "strings"

type fileFormat string

const (
	JPEG fileFormat = "JPEG"
	PNG  fileFormat = "PNG"
	EXR  fileFormat = "OPEN_EXR"
)

type Args struct {
	PythonExpression string
	Format           fileFormat
	// Set the render path and file name. Use // at the start of the path to render relative to the blend-file.
	// he # characters are replaced by the frame number, and used to define zero padding.
	//  animation_##_test.png becomes animation_01_test.png
	//  test-######.png becomes test-000001.png
	// When the filename does not contain #, The suffix #### is added to the filename.
	RenderOutput string
	Range        string
}

func (a Args) ToArguments(fileName string) []string {
	var args []string
	args = append(args, fileName)

	if a.PythonExpression != "" {
		args = append(args, "--python-expr", a.PythonExpression)
	}

	if a.Format == "" {
		panic("missing file format")
	}
	args = append(args, "-F", string(a.Format))

	args = append(args, "-b")
	args = append(args, "-x", "1")

	if a.RenderOutput != "" {
		args = append(args, "-o", a.RenderOutput)
	}

	switch {
	case a.Range == "":
		args = append(args, "-a")
	case strings.Contains(a.Range, ".."):
		parts := strings.Split(a.Range, "..")
		args = append(args, "-s", parts[0])
		args = append(args, "-e", parts[1])
		args = append(args, "-a")
	default:
		args = append(args, "-f", a.Range)
	}

	args = append(args, "--")
	args = append(args, "--cycles-device", "OPTIX")

	return args
}
