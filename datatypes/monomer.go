package datatypes

import (
	"errors"
	"fmt"
	"polymers/base"
	"polymers/outputformat"
)

type MonomerProperty uint16

const (
	MonomerPropertyCristallized MonomerProperty = iota
)

type Monomer struct {
	coords      base.Vector3DF
	MonomerType base.MendeleevTableElement
	PrevMonomer *Monomer
	NextMonomer *Monomer
	sides       map[Side]*Connection
	Number      int64
	properties  base.UnorderedSet[MonomerProperty]
}

func NewMonomer(coords base.Vector3DF, monomerType base.MendeleevTableElement) *Monomer {
	newMonomer := new(Monomer)
	newMonomer.MonomerType = monomerType
	newMonomer.coords = coords
	newMonomer.PrevMonomer = nil
	newMonomer.NextMonomer = nil
	newMonomer.Number = -1
	newMonomer.sides = make(map[Side]*Connection)
	newMonomer.properties = make(base.UnorderedSet[MonomerProperty])
	return newMonomer
}

func (monomer *Monomer) IsTypeOf(monType base.MendeleevTableElement) bool {
	return monomer.MonomerType == monType
}

func (monomer *Monomer) IsNotTypeOf(monType base.MendeleevTableElement) bool {
	return monomer.MonomerType != monType
}

func (monomer *Monomer) GetSibling(side Side) (*Monomer, error) {
	conn := monomer.sides[side]
	if conn != nil {
		return conn.GetOtherSide(monomer)
	} else {
		return nil, errors.New("no sibling")
	}
}

func (monomer *Monomer) GetSiblings() ([]*Monomer, error) {
	siblings := make([]*Monomer, 0)
	for _, con := range monomer.sides {
		if con == nil || con.ConnType == ConnectionTypeUndefined {
			continue
		}
		if sibling, err := con.GetOtherSide(monomer); err != nil {
			continue
		} else if sibling == nil || sibling.IsTypeOf(base.MendeleevTableElementUndefined) {
			return nil, errors.New("sibling is corrupted")
		} else {
			siblings = append(siblings, sibling)
		}
	}
	return siblings, nil
}

func (monomer *Monomer) GetSiblingsAlongAxis(axis base.Axis) []*Monomer {
	printer := outputformat.GetPrint()
	axisV := base.AxisToVector[axis]
	siblings := make([]*Monomer, 0)
	for _, conn := range monomer.sides {
		connVector, err := conn.GetVectorFrom(monomer)
		if err != nil {
			printer.PrintflnError("GetSiblingsAlongAxis: %s", err.Error())
			continue
		}
		if base.DotProduct(connVector, axisV) >= 0 {
			other, _ := conn.GetOtherSide(monomer)
			siblings = append(siblings, other)
		}
	}
	return siblings
}

func (monomer *Monomer) GetSiblingsAlongAxisStrict(axis base.Axis) []*Monomer {
	printer := outputformat.GetPrint()
	axisV := base.AxisToVector[axis]
	siblings := make([]*Monomer, 0)
	for _, conn := range monomer.sides {
		connVector, err := conn.GetVectorFrom(monomer)
		if err != nil {
			printer.PrintflnError("GetSiblingsAlongAxis: %s", err.Error())
			continue
		}
		if base.DotProduct(connVector, axisV) > 0 {
			other, _ := conn.GetOtherSide(monomer)
			siblings = append(siblings, other)
		}
	}
	return siblings
}

func (monomer *Monomer) GetSideOfSibling(otherMon *Monomer) Side {
	for side, conn := range monomer.sides {
		if conn == nil {
			continue
		}

		sibling, _ := conn.GetOtherSide(monomer)
		if MonomersAreEqual(otherMon, sibling) {
			return side
		}
	}

	return SideUndefined
}

func (monomer *Monomer) GetTypeOfConnectionWithSide(side Side) ConnectionType {
	conn, ok := monomer.sides[side]
	if conn != nil && ok {
		return conn.ConnType
	} else {
		return ConnectionTypeUndefined
	}
}

func (monomer *Monomer) Coords() base.Vector3DF {
	return monomer.coords
}

func (monomer *Monomer) Copy() *Monomer {
	newMon := NewMonomer(monomer.coords, monomer.MonomerType)
	newMon.NextMonomer = monomer.NextMonomer
	newMon.PrevMonomer = monomer.PrevMonomer
	newMon.Number = monomer.Number
	newMon.sides = monomer.sides
	return newMon
}

func (monomer *Monomer) DeepCopy(field IField) *Monomer {
	newMon := NewMonomer(monomer.coords, monomer.MonomerType)
	newMon.DeepCopyFrom(monomer, field)
	return newMon
}

func (monomer *Monomer) DeepCopyFrom(other *Monomer, field IField) {
	if monomer.coords != other.coords {
		return
	}
	if other.NextMonomer != nil {
		monomer.NextMonomer = field.GetMonomerByCoords(other.NextMonomer.coords)
	} else {
		monomer.NextMonomer = nil
	}

	if other.PrevMonomer != nil {
		monomer.PrevMonomer = field.GetMonomerByCoords(other.PrevMonomer.coords)
	} else {
		monomer.PrevMonomer = nil
	}

	monomer.Number = other.Number
	for _, conn := range other.sides {
		otherSideOfOther, err := conn.GetOtherSide(other)
		if err != nil {
			continue
		}
		MakeConnection(monomer, field.GetMonomerByCoords(otherSideOfOther.coords), conn.ConnType)
	}
	monomer.MonomerType = other.MonomerType
	for property := range other.properties {
		monomer.properties.Insert(property)
	}
}

func MonomersAreEqual(left, right *Monomer) bool {
	if left == nil && right == nil {
		return true
	}
	if left == nil || right == nil {
		return false
	}

	return base.VectorsAreEqualF(left.coords, right.coords) &&
		left.Number == right.Number
}

func GetSideByMonomers(from, to *Monomer) Side {
	if from == nil || to == nil {
		return SideUndefined
	}
	return base.SubtractVecF(to.coords, from.coords)
}

type MonomerJSON struct {
	Coords      base.Vector3DF
	MonomerType base.MendeleevTableElement
	PrevMonomer base.Vector3DF
	NextMonomer base.Vector3DF
	Sides       map[Side]ConnectionJSON
	Number      int64
}

func (monomer *Monomer) ToJSON() MonomerJSON {
	var obj MonomerJSON
	obj.Coords = monomer.coords
	obj.MonomerType = monomer.MonomerType
	if monomer.PrevMonomer != nil {
		obj.PrevMonomer = monomer.PrevMonomer.coords
	}
	if monomer.NextMonomer != nil {
		obj.NextMonomer = monomer.NextMonomer.coords
	}
	obj.Sides = make(map[Side]ConnectionJSON)
	for key, value := range monomer.sides {
		obj.Sides[key] = value.ToJSON()
	}
	obj.Number = monomer.Number
	return obj
}

func (monomer *Monomer) HasProperty(property MonomerProperty) bool {
	return monomer.properties.Contains(property)
}

func (monomer *Monomer) SetProperty(property MonomerProperty) {
	monomer.properties.Insert(property)
}

func (monomer *Monomer) RemoveProperty(property MonomerProperty) {
	if monomer.HasProperty(property) {
		monomer.properties.Remove(property)
	}
}

// For testing purposes only
func (monomer *Monomer) CheckConsistency() error {
	for side, connection := range monomer.sides {
		if connection == nil {
			return fmt.Errorf("для стороны %v отсутствует объект соединения", side)
		}
		if !base.VectorsAreEqualF(connection.monomers[0].coords, monomer.coords) &&
			!base.VectorsAreEqualF(connection.monomers[1].coords, monomer.coords) {
			return fmt.Errorf("мономер с координатами %v имеет не своё соединение с мономерами %v и %v", monomer.coords, connection.monomers[0], connection.monomers[1])
		}
	}
	return nil
}
