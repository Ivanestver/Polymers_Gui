package trajectories

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
)

type ITrajFileReader interface {
	Prepare() error
	Move(setNewCoords func(number int64, x, y, z float64) error) (bool, error)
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
