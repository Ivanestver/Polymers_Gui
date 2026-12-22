package trajectories

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"polymers/base"
	"polymers/outputformat"
	"strconv"
	"strings"
)

type ITrajFileReader interface {
	Prepare() error
	Move(setNewCoords func(number int64, x, y, z float64) error) bool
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
		panic("car: not implemented")
	default:
		return nil, fmt.Errorf("%s: неизвестное расширение", extension)
	}
}

type AsciiTrajFileReader struct {
	file            *os.File
	fileReader      *bufio.Scanner
	numberOfAtoms   int
	currentTimestep int
}

func (reader *AsciiTrajFileReader) Prepare() error {
	for reader.fileReader.Scan() {
		if strings.Contains(reader.fileReader.Text(), "TotAtms") {
			line := reader.fileReader.Text()
			line = strings.Trim(line, " ")
			line = base.ReduceSpacesToSingle(line)
			parts := strings.Split(line, " ")
			numberOfAtoms, err := strconv.Atoi(parts[4])
			if err == nil {
				reader.numberOfAtoms = numberOfAtoms
				return nil
			} else {
				return err
			}
		}
	}
	return errors.New("больше нет секций NUMBER OF ATOMS")
}

func (reader *AsciiTrajFileReader) Move(setNewCoords func(number int64, x, y, z float64) error) bool {
	for reader.fileReader.Scan() {
		if strings.Contains(reader.fileReader.Text(), "Coordinates") {
			reader.currentTimestep += 1
			for i := range reader.numberOfAtoms {
				line := base.ReduceSpacesToSingle(reader.fileReader.Text())
				line = strings.Trim(line, " ")
				number, x, y, z, err := reader.getCoords(line)
				if err != nil {
					outputformat.GetPrint().PrintflnError("Строка %d: %s", i+1, err.Error())
					return false
				}
				if err := setNewCoords(number, x, y, z); err != nil {
					outputformat.GetPrint().PrintflnError("Строка %d: %s", i+1, err.Error())
				}
				reader.fileReader.Scan()
			}
			return true
		}
	}
	return false
}

func (reader *AsciiTrajFileReader) getCoords(line string) (number int64, x, y, z float64, err error) {
	parts := strings.Split(line, " ")
	numberStr := parts[len(parts)-4]
	number, err = strconv.ParseInt(numberStr, 10, 64)
	if err != nil {
		return 0, 0, 0, 0, err
	}
	xStr := parts[len(parts)-3]
	x, err = strconv.ParseFloat(xStr, 64)
	if err != nil {
		return 0, 0, 0, 0, err
	}
	yStr := parts[len(parts)-2]
	y, err = strconv.ParseFloat(yStr, 64)
	if err != nil {
		return 0, 0, 0, 0, err
	}
	zStr := parts[len(parts)-1]
	z, err = strconv.ParseFloat(zStr, 64)
	if err != nil {
		return 0, 0, 0, 0, err
	}

	return
}

func (reader *AsciiTrajFileReader) GetCurrentTimestemp() int {
	return reader.currentTimestep
}

func (reader *AsciiTrajFileReader) Close() error {
	return reader.file.Close()
}
