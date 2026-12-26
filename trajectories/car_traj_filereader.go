package trajectories

import (
	"bufio"
	"fmt"
	"os"
	"polymers/base"
	"polymers/datatypes"
	"polymers/globaldata"
	"strconv"
	"strings"
)

type CarAtomLineModel struct {
	AtomId   int64
	AtomType int
	XS       float64
	YS       float64
	ZS       float64
	IX       int
	IY       int
	IZ       int
}

type CarTrajFileReader struct {
	file            *os.File
	fileReader      *bufio.Scanner
	currentTimestep int
}

func (reader *CarTrajFileReader) Prepare() error {
	return nil
}

func (reader *CarTrajFileReader) Move(monomers map[int64]*datatypes.Monomer, field datatypes.IField) (bool, error) {
	if has, err := reader.readTimestep(); !has {
		return false, nil
	} else if err != nil {
		return false, err
	}
	numberOfAtoms, err := reader.readNumberOfAtoms()
	if err != nil {
		return false, err
	}
	boxBounds, err := reader.readBoxBounds()
	if err != nil {
		return false, err
	}
	if err = reader.applyCoords(numberOfAtoms, boxBounds, monomers, field); err != nil {
		return false, err
	}
	return true, nil
}

func (reader *CarTrajFileReader) readTimestep() (bool, error) {
	if !reader.fileReader.Scan() || !reader.fileReader.Scan() { // move to "ITEM: TIMESTEP" and make 1 step
		return false, nil
	}
	timestep, err := strconv.Atoi(reader.fileReader.Text())
	if err != nil {
		return false, err
	}
	reader.currentTimestep = timestep
	return true, nil
}

func (reader *CarTrajFileReader) readNumberOfAtoms() (int, error) {
	if !reader.fileReader.Scan() || !reader.fileReader.Scan() { // move to "ITEM: NUMBER OF ATOMS" and make 1 step
		return -1, fmt.Errorf("на шаге %d отсутствует секция NUMBER OF ATOMS", reader.currentTimestep)
	}
	numberOfAtoms, err := strconv.Atoi(reader.fileReader.Text())
	if err != nil {
		return -1, err
	}
	return numberOfAtoms, nil
}

func (reader *CarTrajFileReader) readBoxBounds() (globaldata.SpaceDimention, error) {
	if !reader.fileReader.Scan() {
		return globaldata.SpaceDimention{}, fmt.Errorf("на шаге %d секция BOX BOUNDS оказалась неполной", reader.currentTimestep)
	}
	boxBounds := globaldata.SpaceDimention{}
	for i := range base.AxisCount {
		if !reader.fileReader.Scan() {
			return globaldata.SpaceDimention{}, fmt.Errorf("на шаге %d секция BOX BOUNDS оказалась неполной", reader.currentTimestep)
		}
		line := reader.fileReader.Text()
		parts := strings.Split(line, " ")
		if len(parts) != 2 {
			return globaldata.SpaceDimention{}, fmt.Errorf("на шаге %d координата %s записана в неверном формате", reader.currentTimestep, i.ToString())
		}
		lower, err := strconv.ParseFloat(parts[0], 64)
		if err != nil {
			return globaldata.SpaceDimention{}, err
		}
		higher, err := strconv.ParseFloat(parts[1], 64)
		if err != nil {
			return globaldata.SpaceDimention{}, err
		}
		boxBounds[i].Lower = lower
		boxBounds[i].Higher = higher
	}
	return boxBounds, nil
}

func (reader *CarTrajFileReader) applyCoords(numberOfAtoms int, boxBounds globaldata.SpaceDimention, monomers map[int64]*datatypes.Monomer, field datatypes.IField) error {
	if !reader.fileReader.Scan() { // move to "ITEM: ATOMS" and make 1 step
		return fmt.Errorf("на шаге %d отсутствует секция ATOMS", reader.currentTimestep)
	}
	massCenter := base.IdentityVectorF()
	newCoordsMap := make(map[int64]base.Vector3DF)
	for i := range numberOfAtoms {
		if !reader.fileReader.Scan() { // move to "ITEM: ATOMS" and make 1 step
			return fmt.Errorf("на шаге %d атомов меньше заявленного. Прочитано %d, должно быть %d", reader.currentTimestep, i, numberOfAtoms)
		}
		model, err := reader.readATOMSline(reader.fileReader.Text())
		if err != nil {
			return err
		}
		newCoords := base.Vector3DF{}
		newCoords[base.AxisX] = getRealCoord(model.XS, float64(model.IX), boxBounds[base.AxisX].Lower, boxBounds[base.AxisX].Higher)
		newCoords[base.AxisY] = getRealCoord(model.YS, float64(model.IY), boxBounds[base.AxisY].Lower, boxBounds[base.AxisY].Higher)
		newCoords[base.AxisZ] = getRealCoord(model.ZS, float64(model.IZ), boxBounds[base.AxisZ].Lower, boxBounds[base.AxisZ].Higher)
		newCoordsMap[model.AtomId] = newCoords
		massCenter[base.AxisX] += newCoords[base.AxisX]
		massCenter[base.AxisY] += newCoords[base.AxisY]
		massCenter[base.AxisZ] += newCoords[base.AxisZ]
	}
	massCenter.MultiplyByConstantF(1.0 / float64(numberOfAtoms))
	for atomID, coords := range newCoordsMap {
		monomer, ok := monomers[atomID]
		if !ok {
			return fmt.Errorf("нет мономера с координатами с id = %d", atomID)
		}
		coords[base.AxisX] -= massCenter[base.AxisX]
		coords[base.AxisY] -= massCenter[base.AxisY]
		coords[base.AxisZ] -= massCenter[base.AxisZ]
		updateSpaceDimention(coords)
		field.MoveMonomer(monomer, coords)
	}
	return nil
}

func getRealCoord(s, i, lower, higher float64) float64 {
	return lower + (s+i)*(higher-lower)
}

func (reader *CarTrajFileReader) readATOMSline(line string) (CarAtomLineModel, error) {
	parts := strings.Split(line, " ")
	if len(parts) != 8 {
		return CarAtomLineModel{}, fmt.Errorf("на шаге %d строка \"%s\" не соответствует шаблону", reader.currentTimestep, line)
	}
	atomId, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return CarAtomLineModel{}, err
	}
	atomType, err := strconv.Atoi(parts[1])
	if err != nil {
		return CarAtomLineModel{}, err
	}
	xs, err := strconv.ParseFloat(parts[2], 64)
	if err != nil {
		return CarAtomLineModel{}, err
	}
	ys, err := strconv.ParseFloat(parts[3], 64)
	if err != nil {
		return CarAtomLineModel{}, err
	}
	zs, err := strconv.ParseFloat(parts[4], 64)
	if err != nil {
		return CarAtomLineModel{}, err
	}
	ix, err := strconv.Atoi(parts[5])
	if err != nil {
		return CarAtomLineModel{}, err
	}
	iy, err := strconv.Atoi(parts[6])
	if err != nil {
		return CarAtomLineModel{}, err
	}
	iz, err := strconv.Atoi(parts[7])
	if err != nil {
		return CarAtomLineModel{}, err
	}
	return CarAtomLineModel{
		AtomId:   atomId,
		AtomType: atomType,
		XS:       xs,
		YS:       ys,
		ZS:       zs,
		IX:       ix,
		IY:       iy,
		IZ:       iz,
	}, nil
}

func updateSpaceDimention(coords base.Vector3DF) {
	spaceDimention := &globaldata.GetGlobalData().SpaceDimention
	spaceDimention[base.AxisX].Lower = min(spaceDimention[base.AxisX].Lower, coords[base.AxisX])
	spaceDimention[base.AxisY].Lower = min(spaceDimention[base.AxisY].Lower, coords[base.AxisY])
	spaceDimention[base.AxisZ].Lower = min(spaceDimention[base.AxisZ].Lower, coords[base.AxisZ])
	spaceDimention[base.AxisX].Higher = max(spaceDimention[base.AxisX].Higher, coords[base.AxisX])
	spaceDimention[base.AxisY].Higher = max(spaceDimention[base.AxisY].Higher, coords[base.AxisY])
	spaceDimention[base.AxisZ].Higher = max(spaceDimention[base.AxisZ].Higher, coords[base.AxisZ])
}

func (reader *CarTrajFileReader) GetCurrentTimestemp() int {
	return reader.currentTimestep
}

func (reader *CarTrajFileReader) Close() error {
	return reader.file.Close()
}
