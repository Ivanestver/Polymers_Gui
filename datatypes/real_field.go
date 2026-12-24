package datatypes

import (
	"fmt"
	"math"
	"polymers/base"
	"polymers/globaldata"
	"slices"
)

type _CmpResult int

const (
	_Less _CmpResult = iota
	_Exact
	_Greater
)

type _Node struct {
	Coordinate float64
	Subnodes   []_Node
	Monomer    *Monomer
}

func (node *_Node) DeepCopy(field IField) _Node {
	newNode := _Node{
		Coordinate: node.Coordinate,
		Subnodes:   make([]_Node, len(node.Subnodes)),
	}
	for i, subnode := range node.Subnodes {
		newNode.Subnodes[i] = subnode.DeepCopy(field)
	}
	if node.Monomer != nil {
		newNode.Monomer = node.Monomer.DeepCopy(field)
	}
	return newNode
}

type _RealFieldStorage struct {
	Nodes []_Node
}

func createRealFieldStorage() *_RealFieldStorage {
	return &_RealFieldStorage{
		Nodes: make([]_Node, 0),
	}
}

func (storage *_RealFieldStorage) DeepCopy(field IField) *_RealFieldStorage {
	newStorage := &_RealFieldStorage{
		Nodes: make([]_Node, len(storage.Nodes)),
	}
	for i, node := range storage.Nodes {
		newStorage.Nodes[i] = node.DeepCopy(field)
	}
	return newStorage
}

func (realField *_RealFieldStorage) GetMonomer(coords base.Vector3DF) *Monomer {
	if monomer := realField.findMonomerByCoords(coords); monomer != nil {
		return monomer
	} else {
		realField.addMonomer(coords, nil)
		return realField.findMonomerByCoords(coords)
	}
}

func (realField *_RealFieldStorage) addMonomer(coords base.Vector3DF, monomer *Monomer) {
	if leftX, isExact := realField.find(coords[base.AxisX], realField.Nodes); isExact {
		subnodes := realField.Nodes[leftX].Subnodes
		if leftY, isExact := realField.find(coords[base.AxisY], subnodes); isExact {
			subnodes := subnodes[leftY].Subnodes
			if leftZ, isExact := realField.find(coords[base.AxisZ], subnodes); !isExact {
				if monomer == nil {
					monomer = NewMonomer(coords, base.C)
				}
				realField.insert(_Node{
					Coordinate: coords[base.AxisZ],
					Monomer:    monomer,
				}, leftZ, &realField.Nodes[leftX].Subnodes[leftY].Subnodes)
			}
		} else {
			if monomer == nil {
				monomer = NewMonomer(coords, base.C)
			}
			realField.insert(_Node{
				Coordinate: coords[base.AxisY],
				Subnodes: []_Node{
					{
						Coordinate: coords[base.AxisZ],
						Monomer:    monomer,
					},
				},
			}, leftY, &realField.Nodes[leftX].Subnodes)
		}
	} else {
		if monomer == nil {
			monomer = NewMonomer(coords, base.C)
		}
		realField.insert(_Node{
			Coordinate: coords[base.AxisX],
			Subnodes: []_Node{
				{
					Coordinate: coords[base.AxisY],
					Subnodes: []_Node{
						{
							Coordinate: coords[base.AxisZ],
							Monomer:    monomer,
						},
					},
				},
			},
		}, leftX, &realField.Nodes)
	}
}

func (realField *_RealFieldStorage) findMonomerByCoords(coords base.Vector3DF) *Monomer {
	if leftX, isExact := realField.find(coords[base.AxisX], realField.Nodes); isExact {
		subnodes := realField.Nodes[leftX].Subnodes
		if leftY, isExact := realField.find(coords[base.AxisY], subnodes); isExact {
			subnodes := subnodes[leftY].Subnodes
			if leftZ, isExact := realField.find(coords[base.AxisZ], subnodes); isExact {
				return subnodes[leftZ].Monomer
			} else {
				return nil
			}
		} else {
			return nil
		}
	} else {
		return nil
	}
}

func (realField *_RealFieldStorage) insert(what _Node, after int, where *[]_Node) {
	if after >= len(*where)-1 {
		*where = append(*where, what)
	} else if after == -1 {
		*where = append([]_Node{what}, (*where)...)
	} else {
		*where = append((*where)[:after+1], append([]_Node{what}, (*where)[after+1:]...)...)
	}

	if !slices.IsSortedFunc(*where, func(left, right _Node) int {
		if left.Coordinate < right.Coordinate {
			return -1
		} else if left.Coordinate > right.Coordinate {
			return 1
		} else {
			return 0
		}
	}) {
		panic("Not sorted")
	}
}

func (realField *_RealFieldStorage) find(value float64, nodes []_Node) (index int, isExact bool) {
	index = -1
	left := 0
	right := len(nodes) - 1
	isExact = false
	if len(nodes) == 0 {
		return
	}
	if base.CompareFloatWithE(value, nodes[left].Coordinate, base.Epsilon) {
		index = left
		isExact = true
		return
	}
	if base.CompareFloatWithE(value, nodes[right].Coordinate, base.Epsilon) {
		index = right
		isExact = true
		return
	}
	for left+1 < right {
		if base.CompareFloatWithE(value, nodes[left].Coordinate, base.Epsilon) {
			index = left
			isExact = true
			return
		}
		if base.CompareFloatWithE(value, nodes[right].Coordinate, base.Epsilon) {
			index = right
			isExact = true
			return
		}
		m := (left + right) / 2
		middle := nodes[m].Coordinate
		if base.CompareFloatWithE(value, middle, base.Epsilon) {
			index = m
			isExact = true
			return
		} else if value < middle {
			right = m
		} else {
			left = m
		}
	}
	if base.CompareFloatWithE(value, nodes[left].Coordinate, base.Epsilon) {
		isExact = true
		index = left
	} else if base.CompareFloatWithE(value, nodes[right].Coordinate, base.Epsilon) {
		isExact = true
		index = right
	} else {
		isExact = false
		if value < nodes[0].Coordinate {
			index = -1
		} else if value > nodes[len(nodes)-1].Coordinate {
			index = len(nodes) - 1
		} else {
			index = left
		}
	}
	return
}

func (realField *_RealFieldStorage) remove(coords base.Vector3DF) bool {
	if pointOnX, isExact := realField.find(coords[base.AxisX], realField.Nodes); isExact {
		subnodesOnY := realField.Nodes[pointOnX].Subnodes
		if pointOnY, isExact := realField.find(coords[base.AxisY], subnodesOnY); isExact {
			subnodesOnZ := subnodesOnY[pointOnY].Subnodes
			if pointToElement, isExact := realField.find(coords[base.AxisZ], subnodesOnZ); isExact {
				subnodesOnY[pointOnY].Subnodes = slices.Delete(subnodesOnY[pointOnY].Subnodes, pointToElement, pointToElement+1)
				if len(subnodesOnY[pointOnY].Subnodes) == 0 {
					realField.Nodes[pointOnX].Subnodes = slices.Delete(realField.Nodes[pointOnX].Subnodes, pointOnY, pointOnY+1)
				}
				if len(realField.Nodes[pointOnX].Subnodes) == 0 {
					realField.Nodes = slices.Delete(realField.Nodes, pointOnX, pointOnX+1)
				}
				return true
			} else {
				return false
			}
		} else {
			return false
		}
	} else {
		return false
	}
}

type RealField struct {
	storage *_RealFieldStorage
}

func NewRealField(restrictions [3][2]float64) *RealField {
	realField := &RealField{}
	globaldata.SetSpaceDimention(globaldata.SpaceDimention{
		{Lower: restrictions[0][0], Higher: restrictions[0][1]},
		{Lower: restrictions[1][0], Higher: restrictions[1][1]},
		{Lower: restrictions[2][0], Higher: restrictions[2][1]},
	})
	realField.storage = createRealFieldStorage()
	return realField
}

func (realField *RealField) GetType() FieldType {
	return FieldTypeReal
}

func (realField *RealField) MakeFilled(monomer *Monomer) {
	if globaldata.GetGlobalData().SpaceDimention.PointInSpace(&monomer.coords) {
		realField.storage.addMonomer(monomer.coords, monomer)
	}
}

func (realField *RealField) MakeFree(monomer *Monomer) {
	if globaldata.GetGlobalData().SpaceDimention.PointInSpace(&monomer.coords) {
		realField.storage.remove(monomer.coords)
	}
}

func (realField *RealField) IsFree(coords base.Vector3DF) bool {
	if globaldata.GetGlobalData().SpaceDimention.PointInSpace(&coords) {
		mon := realField.storage.findMonomerByCoords(coords)
		return mon == nil
	} else {
		return false
	}
}

func (realField *RealField) GetMonomerByCoords(coords base.Vector3DF) *Monomer {
	if !globaldata.GetGlobalData().SpaceDimention.PointInSpace(&coords) {
		return nil
	}
	// roundedCoords := realField.roundCoords(coords)
	// if m, ok := realField.monomers[roundedCoords]; ok {
	// 	return m
	// } else {
	// 	m1 := NewMonomer(roundedCoords, base.C)
	// 	realField.monomers[roundedCoords] = m1
	// 	return m1
	// }
	return realField.storage.GetMonomer(coords)
}

func (realField *RealField) roundCoords(coords base.Vector3DF) base.Vector3DF {
	return base.Vector3DF{
		math.Round(coords[base.AxisX]*10000) / 10000.0,
		math.Round(coords[base.AxisY]*10000) / 10000.0,
		math.Round(coords[base.AxisZ]*10000) / 10000.0,
	}
}

func (realField *RealField) MoveMonomer(monomer *Monomer, to base.Vector3DF) error {
	if !realField.storage.remove(monomer.coords) {
		return fmt.Errorf("нет указанного мономера: %v", monomer.coords)
	}
	monomer.coords = to
	realField.storage.addMonomer(monomer.coords, monomer)
	return nil
}

func (realField *RealField) GetMonomersWithin(lower, higher base.Vector3DF) []*Monomer {
	panic("GetMonomersWithin must be rewritten with RealFieldStorage")
	// isIn := func(point base.Vector3DF) bool {
	// 	return base.PointInSpace(&point, &lower, &higher)
	// }
	// monomers := make([]*Monomer, 0)
	// for point, mon := range realField.monomers {
	// 	if isIn(point) {
	// 		monomers = append(monomers, mon)
	// 	}
	// }
	// return monomers
}

func (realField *RealField) GetMinMonomersByAxis(axis base.Axis) []*Monomer {
	panic("GetMinMonomersByAxis must be rewritten with RealFieldStorage")
	// minMonomers := make([]*Monomer, 0)
	// for point, mon := range realField.monomers {
	// 	if len(minMonomers) == 0 || point[axis] < minMonomers[0].Coords()[axis] {
	// 		minMonomers = []*Monomer{mon}
	// 	} else if base.CompareFloat(point[axis], minMonomers[0].Coords()[axis]) {
	// 		minMonomers = append(minMonomers, mon)
	// 	} else {
	// 		continue
	// 	}
	// }
	// return minMonomers
}

func (realField *RealField) GetMaxMonomersByAxis(axis base.Axis) []*Monomer {
	panic("GetMaxMonomersByAxis must be rewritten with RealFieldStorage")
	// minMonomers := make([]*Monomer, 0)
	// for point, mon := range realField.monomers {
	// 	if len(minMonomers) == 0 || point[axis] > minMonomers[0].Coords()[axis] {
	// 		minMonomers = []*Monomer{mon}
	// 	} else if base.CompareFloat(point[axis], minMonomers[0].Coords()[axis]) {
	// 		minMonomers = append(minMonomers, mon)
	// 	} else {
	// 		continue
	// 	}
	// }
	// return minMonomers
}

func (realField *RealField) DeepCopy() IField {
	newRealField := realField.CopyFieldOnly()
	newRealField.(*RealField).storage = realField.storage.DeepCopy(realField)
	if err := realField.CheckConsistency(); err != nil {
		panic(err.Error())
	}
	return newRealField
}

func (field *RealField) CopyFieldOnly() IField {
	spaceDimention := globaldata.GetGlobalData().SpaceDimention
	newRealField := NewRealField([3][2]float64{
		{spaceDimention[base.AxisX].Lower, spaceDimention[base.AxisX].Higher},
		{spaceDimention[base.AxisY].Lower, spaceDimention[base.AxisY].Higher},
		{spaceDimention[base.AxisZ].Lower, spaceDimention[base.AxisZ].Higher},
	})
	return newRealField
}

func (field *RealField) CheckConsistency() error {
	stack := base.Stack{}
	for _, node := range field.storage.Nodes {
		stack.Push(node)
	}
	for !stack.IsEmpty() {
		obj, ok := stack.Pop()
		if !ok {
			continue
		}
		node := obj.(_Node)
		if node.Monomer != nil {
			if err := node.Monomer.CheckConsistency(); err != nil {
				return err
			}
		} else {
			for _, n := range node.Subnodes {
				stack.Push(n)
			}
		}
	}
	return nil
}
