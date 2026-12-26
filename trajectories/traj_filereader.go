package trajectories

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"polymers/base"
	"polymers/datatypes"
	"polymers/globaldata"
)

type ITrajFileReader interface {
	Prepare() error
	Move(monomers map[int64]*datatypes.Monomer, field datatypes.IField) (bool, error)
	GetCurrentTimestemp() int
	Close() error
}

func CreateFileReader(filename string) (ITrajFileReader, error) {
	extension := filepath.Ext(filename)
	switch extension {
	case ".ascii":
		file, err := os.Open(filename)
		if err != nil {
			return nil, err
		}
		return &AsciiTrajFileReader{
			file:            file,
			fileReader:      bufio.NewScanner(file),
			numberOfAtoms:   0,
			currentTimestep: 0,
		}, nil
	case ".car":
		file, err := os.Open(filename)
		if err != nil {
			return nil, err
		}
		return &CarTrajFileReader{
			file:            file,
			fileReader:      bufio.NewScanner(file),
			currentTimestep: 0,
		}, nil
	default:
		return nil, fmt.Errorf("%s: неизвестное расширение", extension)
	}
}

func setNewCoords(mon *datatypes.Monomer, field datatypes.IField, x, y, z float64) error {
	newSpaceDimention := &globaldata.GetGlobalData().SpaceDimention
	newSpaceDimention[base.AxisX].Lower = min(newSpaceDimention[base.AxisX].Lower, x)
	newSpaceDimention[base.AxisX].Higher = max(newSpaceDimention[base.AxisX].Higher, x)
	newSpaceDimention[base.AxisY].Lower = min(newSpaceDimention[base.AxisY].Lower, y)
	newSpaceDimention[base.AxisY].Higher = max(newSpaceDimention[base.AxisY].Higher, y)
	newSpaceDimention[base.AxisZ].Lower = min(newSpaceDimention[base.AxisZ].Lower, z)
	newSpaceDimention[base.AxisZ].Higher = max(newSpaceDimention[base.AxisZ].Higher, z)
	return field.MoveMonomer(mon, base.Vector3DF{x, y, z})
}
