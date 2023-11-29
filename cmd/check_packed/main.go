package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/mewspring/blend"
	"github.com/mewspring/blend/block"
	v305 "github.com/mewspring/blend/block/v305"
	v400 "github.com/mewspring/blend/block/v400"
	v401 "github.com/mewspring/blend/block/v401"
	"github.com/mewspring/blend/file"
)

func main() {
	if len(os.Args) != 2 {
		log.Println("invalid parameters given")
		return
	}

	info, err := doThings(os.Args[1])
	if err != nil {
		log.Println(err)
		return
	}

	log.Println(info.String())
}

func doThings(fileName string) (objectInfo, error) {
	var objInfo objectInfo

	f, err := os.Open(fileName)
	if err != nil {
		return objInfo, err
	}
	defer f.Close()

	reader, err := file.NewReader(f)
	if err != nil {
		return objectInfo{}, err
	}
	defer reader.Close()

	b, err := blend.Decode(reader)
	if err != nil {
		return objectInfo{}, err
	}

	dna, err := b.GetDNA()
	if err != nil {
		return objInfo, fmt.Errorf("fetching dna: %v", err)
	}

	for _, blk := range b.Blocks {
		switch blk.Hdr.Code {
		case block.CodeSC, block.CodeIM:
			break
		default:
			continue
		}

		if err = blk.ParseBody(dna); err != nil {
			return objInfo, fmt.Errorf("parsing block body: %v", err)
		}

		switch body := blk.Body.(type) {
		case *v401.Scene:
			objInfo.start = int(body.R.Sfra)
			objInfo.end = int(body.R.Efra)
		case *v400.Scene:
			objInfo.start = int(body.R.Sfra)
			objInfo.end = int(body.R.Efra)
		case *v305.Scene:
			objInfo.start = int(body.R.Sfra)
			objInfo.end = int(body.R.Efra)
		case *v305.Image:
			if !body.Packedfile.Valid() {
				continue
			}
			name := int8SliceToString(body.Name[:])
			if len(name) == 0 {
				continue
			}

			name = strings.ReplaceAll(name, "\\", "/")
			objInfo.missingImages = append(objInfo.missingImages, name)
		case *v400.Image:
			if !body.Packedfile.Valid() {
				continue
			}
			name := int8SliceToString(body.Name[:])
			if len(name) == 0 {
				continue
			}

			name = strings.ReplaceAll(name, "\\", "/")
			objInfo.missingImages = append(objInfo.missingImages, name)
		case *v401.Image:
			if !body.Packedfile.Valid() {
				continue
			}
			name := int8SliceToString(body.Name[:])
			if len(name) == 0 {
				continue
			}

			name = strings.ReplaceAll(name, "\\", "/")
			objInfo.missingImages = append(objInfo.missingImages, name)
		}
	}

	return objInfo, nil
}

type objectInfo struct {
	start         int
	end           int
	missingImages []string
}

func (o objectInfo) String() string {
	return fmt.Sprintf("Start: %d; End: %d; Missing Images: \n%s", o.start, o.end, strings.Join(o.missingImages, "\n"))
}

func int8SliceToString(s []uint8) string {
	var sb strings.Builder
	for _, v := range s {
		if v == 0 {
			break
		}
		sb.WriteByte(v)
	}
	return sb.String()
}
