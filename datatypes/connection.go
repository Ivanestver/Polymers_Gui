package datatypes

import (
	"errors"
	"fmt"
	"polymers/base"
)

type Connection struct {
	monomers [2]*Monomer
	ConnType ConnectionType
}

func NewConnection(monomers [2]*Monomer, connType ConnectionType) *Connection {
	newConn := new(Connection)
	copy(newConn.monomers[:], monomers[:])
	newConn.ConnType = connType
	return newConn
}

func (conn *Connection) GetOtherSide(currMonomer *Monomer) (*Monomer, error) {
	if MonomersAreEqual(conn.monomers[0], currMonomer) {
		return conn.monomers[1], nil
	} else if MonomersAreEqual(conn.monomers[1], currMonomer) {
		return conn.monomers[0], nil
	} else {
		return nil, fmt.Errorf("мономер %v не принадлежит связи с концами %v и %v", currMonomer.coords, conn.monomers[0].coords, conn.monomers[1].coords)
	}
}

func (conn *Connection) GetVectorFrom(monomer *Monomer) (base.Vector3DF, error) {
	if other, err := conn.GetOtherSide(monomer); err != nil {
		return base.InvalidVectorF(), err
	} else {
		return base.MakeVectorF(base.Point3DF{
			X: monomer.coords[base.AxisX],
			Y: monomer.coords[base.AxisY],
			Z: monomer.coords[base.AxisZ],
		}, base.Point3DF{
			X: other.coords[base.AxisX],
			Y: other.coords[base.AxisY],
			Z: other.coords[base.AxisZ],
		}), nil
	}
}

func MakeConnection(mon1, mon2 *Monomer, connectionType ConnectionType) error {
	if mon1 == nil || mon2 == nil {
		return errors.New("one of monomers is nil")
	}
	side := GetSideByMonomers(mon1, mon2)
	if base.VectorsAreEqualF(side, SideUndefined) {
		return errors.New("cannot connect non-contiguous monomers")
	}
	conn, ok := mon1.sides[side]
	if !ok {
		newConn := NewConnection([2]*Monomer{mon1, mon2}, connectionType)
		mon1.sides[side] = newConn
		mon2.sides[GetReversedSide(side)] = newConn
	} else {
		_, err := conn.GetOtherSide(mon1)
		if err != nil {
			panic("Two monomers occupy the same location")
		}
		conn.ConnType = connectionType
	}
	return nil
}

func MakeConnectionUnsafe(mon1, mon2 *Monomer, side Side, connectionType ConnectionType) error {
	if mon1 == nil || mon2 == nil {
		return errors.New("either of monomers is nil")
	}
	if side == SideUndefined {
		return errors.New("Side is undefined")
	}
	newConn := NewConnection([2]*Monomer{mon1, mon2}, connectionType)
	mon1.sides[side] = newConn
	mon2.sides[GetReversedSide(side)] = newConn
	return nil
}

func SetConnectionType(mon1, mon2 *Monomer, connType ConnectionType) error {
	if mon1 == nil || mon2 == nil {
		return errors.New("one of monomers is nil")
	}
	side := mon1.GetSideOfSibling(mon2)
	if side == SideUndefined {
		return errors.New("the monomers are not sibiings")
	}
	mon1.sides[side].ConnType = connType
	return nil
}

func BreakConnection(mon1, mon2 *Monomer) error {
	return SetConnectionType(mon1, mon2, ConnectionTypeUndefined)
}

func TierConnection(mon1, mon2 *Monomer, side Side) error {
	if mon1 == nil || mon2 == nil {
		return errors.New("one of monomers is nil")
	}

	reversedSide := GetReversedSide(side)
	currConn, ok := mon1.sides[side]
	if !ok {
		return errors.New("could not receive the connection")
	}
	otherConn, ok := mon2.sides[reversedSide]
	if !ok {
		return errors.New("could not receive the connection on the other side")
	}
	if currConn != otherConn {
		return errors.New("two connection occupy the same place")
	}
	currConn.ConnType = ConnectionTypeUndefined

	return nil
}

func GetConnectionType(sideOne, sideTwo *Monomer) ConnectionType {
	side := GetSideByMonomers(sideOne, sideTwo)
	if base.Contains(GetMovementSides(), side) {
		if (sideOne.NextMonomer != nil && sideOne.NextMonomer == sideTwo) ||
			(sideOne.PrevMonomer != nil && sideOne.PrevMonomer == sideTwo) {
			return ConnectionTypeOne
		} else {
			return ConnectionTypeCrossLinear
		}
	} else if base.Contains(GetSurfaceDiagonalSides(), side) {
		return ConnectionTypeCrossSurface
	} else if base.Contains(GetCubeDiagonalSides(), side) {
		return ConnectionTypeCrossSpacial
	} else {
		return ConnectionTypeUndefined
	}
}

type ConnectionJSON struct {
	monomers [2]base.Vector3DF
	ConnType ConnectionType
}

func (conn *Connection) ToJSON() ConnectionJSON {
	var jsonObj ConnectionJSON
	jsonObj.ConnType = conn.ConnType
	jsonObj.monomers[0] = conn.monomers[0].Coords()
	jsonObj.monomers[1] = conn.monomers[1].Coords()
	return jsonObj
}
