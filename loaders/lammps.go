package loaders

import (
	"fmt"
	"os"
	"polymers/base"
	"polymers/datatypes"
	"polymers/views"

	lammps_parser "github.com/Ivanestver/lammps-file-parser/deserialize"
	lammps_structs "github.com/Ivanestver/lammps-file-parser/structs"
)

type _LammpsLoader struct {
}

func (loader *_LammpsLoader) Load(filename string, fieldType datatypes.FieldType) (*views.GlobulaView, error) {
	content, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	jsonStruct, err := lammps_parser.Deserialize(string(content), filename)
	if err != nil {
		return nil, err
	}
	normalizeAtoms(jsonStruct)
	return parseFromJSON(jsonStruct, fieldType)
}

func parseFromJSON(jsonStruct *lammps_structs.LammpsStruct, fieldType datatypes.FieldType) (*views.GlobulaView, error) {
	field := makeField(fieldType, jsonStruct.SpaceDimention)
	polymers, err := makePolymers(jsonStruct, field, fieldType)
	if err != nil {
		return nil, err
	}
	globula := views.NewGlobulaView(polymers, views.GlobulaThreadType)
	return globula, nil
}

func makeField(fieldType datatypes.FieldType, spaceDimention [3][2]float64) datatypes.IField {
	//return datatypes.NewField(getMaxDimention())
	return datatypes.CreateField(fieldType, spaceDimention)
}

func makePolymers(lammpsStruct *lammps_structs.LammpsStruct, field datatypes.IField, fieldType datatypes.FieldType) ([]datatypes.IPolymer, error) {
	polymersMap := make(map[int]datatypes.IPolymer)
	for _, atom := range lammpsStruct.Atoms {
		moleculeID := atom.MoleculeID - 1
		polymer, ok := polymersMap[moleculeID]
		var a *datatypes.Monomer
		if !ok {
			polymersMap[moleculeID] = datatypes.NewIPolymer(fieldType, field, int64(moleculeID))
			polymer = polymersMap[moleculeID]
		}
		a = field.GetMonomerByCoords(base.Vector3DF{
			atom.X,
			atom.Y,
			atom.Z,
		})
		if a == nil {
			panic("Monomer is nil")
		}
		atomTypeStruct := lammpsStruct.AtomTypes[atom.AtomType-1]
		mendeleevTableElement := base.RecognizeElement(atomTypeStruct.AtomLabel)
		if mendeleevTableElement == base.MendeleevTableElementUndefined {
			panic(fmt.Sprintf("Неизвестный элемент: %s", atomTypeStruct.AtomLabel))
		}
		a.MonomerType = mendeleevTableElement
		a.Number = int64(atom.AtomID)
		polymer.AddMonomerNoConnection(a)
	}

	if err := setupBonds(lammpsStruct, field); err != nil {
		return nil, err
	}

	polymers := make([]datatypes.IPolymer, len(polymersMap))
	for i, polymer := range polymersMap {
		for monNumber := 1; monNumber < polymer.Len(); monNumber++ {
			mon1 := polymer.GetMonomerByIdx(monNumber - 1)
			mon2 := polymer.GetMonomerByIdx(monNumber)
			side := mon1.GetSideOfSibling(mon2)
			if side != datatypes.SideUndefined {
				mon1.NextMonomer = mon2
				mon2.PrevMonomer = mon1
			}
		}
		polymers[i] = polymer
	}
	if err := field.CheckConsistency(); err != nil {
		return nil, err
	}
	return polymers, nil
}

func normalizeAtoms(lammpsStruct *lammps_structs.LammpsStruct) {
	centerOfMasses := lammps_structs.AtomCoords{X: 0, Y: 0, Z: 0}
	for _, atom := range lammpsStruct.Atoms {
		newCoords := atom.AtomCoords
		if atom.PeriodicImageFlags.NX > 0 {
			newCoords.X += float64(atom.PeriodicImageFlags.NX) * lammpsStruct.SpaceDimention[lammps_structs.DimentionTypeX][lammps_structs.DimentionUpperValue]
		}
		if atom.PeriodicImageFlags.NX < 0 {
			newCoords.X += float64(atom.PeriodicImageFlags.NX) * lammpsStruct.SpaceDimention[lammps_structs.DimentionTypeX][lammps_structs.DimentionLowerValue]
		}
		if atom.PeriodicImageFlags.NY > 0 {
			newCoords.Y += float64(atom.PeriodicImageFlags.NY) * lammpsStruct.SpaceDimention[lammps_structs.DimentionTypeY][lammps_structs.DimentionUpperValue]
		}
		if atom.PeriodicImageFlags.NY < 0 {
			newCoords.Y += float64(atom.PeriodicImageFlags.NY) * lammpsStruct.SpaceDimention[lammps_structs.DimentionTypeY][lammps_structs.DimentionLowerValue]
		}
		if atom.PeriodicImageFlags.NZ > 0 {
			newCoords.Z += float64(atom.PeriodicImageFlags.NZ) * lammpsStruct.SpaceDimention[lammps_structs.DimentionTypeZ][lammps_structs.DimentionUpperValue]
		}
		if atom.PeriodicImageFlags.NZ < 0 {
			newCoords.Z += float64(atom.PeriodicImageFlags.NZ) * lammpsStruct.SpaceDimention[lammps_structs.DimentionTypeZ][lammps_structs.DimentionLowerValue]
		}
		centerOfMasses.X += newCoords.X
		centerOfMasses.Y += newCoords.Y
		centerOfMasses.Z += newCoords.Z
	}
	centerOfMasses.X /= float64(len(lammpsStruct.Atoms))
	centerOfMasses.Y /= float64(len(lammpsStruct.Atoms))
	centerOfMasses.Z /= float64(len(lammpsStruct.Atoms))
	newSpaceDimention := &lammpsStruct.SpaceDimention
	for i := range lammpsStruct.Atoms {
		lammpsStruct.Atoms[i].AtomCoords.X -= centerOfMasses.X
		lammpsStruct.Atoms[i].AtomCoords.Y -= centerOfMasses.Y
		lammpsStruct.Atoms[i].AtomCoords.Z -= centerOfMasses.Z
		newSpaceDimention[lammps_structs.DimentionTypeX][lammps_structs.DimentionLowerValue] = min(newSpaceDimention[lammps_structs.DimentionTypeX][lammps_structs.DimentionLowerValue], lammpsStruct.Atoms[i].AtomCoords.X)
		newSpaceDimention[lammps_structs.DimentionTypeX][lammps_structs.DimentionUpperValue] = max(newSpaceDimention[lammps_structs.DimentionTypeX][lammps_structs.DimentionUpperValue], lammpsStruct.Atoms[i].AtomCoords.X)
		newSpaceDimention[lammps_structs.DimentionTypeY][lammps_structs.DimentionLowerValue] = min(newSpaceDimention[lammps_structs.DimentionTypeY][lammps_structs.DimentionLowerValue], lammpsStruct.Atoms[i].AtomCoords.Y)
		newSpaceDimention[lammps_structs.DimentionTypeY][lammps_structs.DimentionUpperValue] = max(newSpaceDimention[lammps_structs.DimentionTypeY][lammps_structs.DimentionUpperValue], lammpsStruct.Atoms[i].AtomCoords.Y)
		newSpaceDimention[lammps_structs.DimentionTypeZ][lammps_structs.DimentionLowerValue] = min(newSpaceDimention[lammps_structs.DimentionTypeZ][lammps_structs.DimentionLowerValue], lammpsStruct.Atoms[i].AtomCoords.Z)
		newSpaceDimention[lammps_structs.DimentionTypeZ][lammps_structs.DimentionUpperValue] = max(newSpaceDimention[lammps_structs.DimentionTypeZ][lammps_structs.DimentionUpperValue], lammpsStruct.Atoms[i].AtomCoords.Z)
	}
}

func setupBonds(lammpsStruct *lammps_structs.LammpsStruct, field datatypes.IField) error {
	for _, bond := range lammpsStruct.Bonds {
		lammpsMon1 := lammpsStruct.Atoms[bond.Ends[0]-1]
		lammpsMon2 := lammpsStruct.Atoms[bond.Ends[1]-1]
		mon1 := field.GetMonomerByCoords(base.Vector3DF{
			lammpsMon1.X,
			lammpsMon1.Y,
			lammpsMon1.Z,
		})
		mon2 := field.GetMonomerByCoords(base.Vector3DF{
			lammpsMon2.X,
			lammpsMon2.Y,
			lammpsMon2.Z,
		})
		side := mon1.GetSideOfSibling(mon2)
		if base.VectorsAreEqualF(side, datatypes.SideUndefined) {
			if err := datatypes.MakeConnection(mon1, mon2, datatypes.ConnectionType{
				Number: bond.ConnectionType,
				Length: lammpsStruct.BondTypes[bond.ConnectionType-1].Length,
			}); err != nil {
				return err
			}
		}
	}
	return nil
}
