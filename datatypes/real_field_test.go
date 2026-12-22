package datatypes

import (
	"polymers/base"
	"polymers/globaldata"
	"testing"
)

func TestCreateRealFieldStorage(t *testing.T) {
	storage := createRealFieldStorage()
	if storage.Nodes == nil {
		t.Fatalf("storage.Nodes is nil")
	}
	if len(storage.Nodes) != 0 {
		t.Fatalf("storage.Nodes contains at least one element")
	}
}

func TestGetMonomerInRealFieldStorage(t *testing.T) {
	storage := createRealFieldStorage()
	testVector := base.Vector3DF{
		1.0,
		2.0,
		3.0,
	}
	monomer := storage.GetMonomer(testVector)
	if monomer == nil {
		t.Fatalf("New monomer is nil")
	}

	if len(storage.Nodes) != 1 {
		t.Fatalf("The length of X axis values must be 1. Got: %d", len(storage.Nodes))
	}
	Yvalues := storage.Nodes[0]
	if Yvalues.Coordinate != 1.0 {
		t.Fatalf("Wrong X value. Expected: %f, got: %f", testVector[base.AxisX], Yvalues.Coordinate)
	}

	if len(Yvalues.Subnodes) != 1 {
		t.Fatalf("The length of Y axis values must be 1. Got: %d", len(Yvalues.Subnodes))
	}
	Zvalues := Yvalues.Subnodes[0]
	if Zvalues.Coordinate != 2.0 {
		t.Fatalf("Wrong Y value. Expected: %f, got: %f", testVector[base.AxisY], Zvalues.Coordinate)
	}

	if len(Zvalues.Subnodes) != 1 {
		t.Fatalf("The length of Y axis values must be 1. Got: %d", len(Yvalues.Subnodes))
	}
	node := Zvalues.Subnodes[0]
	if node.Coordinate != 3.0 {
		t.Fatalf("Wrong Z value. Expected: %f, got: %f", testVector[base.AxisZ], node.Coordinate)
	}
}

func TestRemoveMonomerInRealFieldStorage(t *testing.T) {
	storage := createRealFieldStorage()
	testVector1 := base.Vector3DF{
		1.0,
		2.0,
		3.0,
	}
	testVector2 := base.Vector3DF{
		1.0,
		2.0,
		4.0,
	}
	if monomer := storage.GetMonomer(testVector1); monomer == nil {
		t.Fatalf("New monomer of %v is nil", testVector1)
	}
	if monomer := storage.GetMonomer(testVector2); monomer == nil {
		t.Fatalf("New monomer of %v is nil", testVector2)
	}
	if !storage.remove(testVector1) {
		t.Fatalf("The vector of %v removal failed", testVector1)
	}

	if len(storage.Nodes) != 1 {
		t.Fatalf("The length of X axis values must be 1. Got: %d", len(storage.Nodes))
	}
	Yvalues := storage.Nodes[0]
	if Yvalues.Coordinate != testVector2[base.AxisX] {
		t.Fatalf("Wrong X value. Expected: %f, got: %f", testVector2[base.AxisX], Yvalues.Coordinate)
	}

	if len(Yvalues.Subnodes) != 1 {
		t.Fatalf("The length of Y axis values must be 1. Got: %d", len(Yvalues.Subnodes))
	}
	Zvalues := Yvalues.Subnodes[0]
	if Zvalues.Coordinate != testVector2[base.AxisY] {
		t.Fatalf("Wrong Y value. Expected: %f, got: %f", testVector2[base.AxisY], Zvalues.Coordinate)
	}

	if len(Zvalues.Subnodes) != 1 {
		t.Fatalf("The length of Y axis values must be 1. Got: %d", len(Yvalues.Subnodes))
	}
	node := Zvalues.Subnodes[0]
	if node.Coordinate != testVector2[base.AxisZ] {
		t.Fatalf("Wrong Z value. Expected: %f, got: %f", testVector2[base.AxisZ], node.Coordinate)
	}
}

func TestRemoveDifferentMonomerInRealFieldStorage(t *testing.T) {
	storage := createRealFieldStorage()
	testVector1 := base.Vector3DF{
		0.0,
		1.0,
		2.0,
	}
	testVector2 := base.Vector3DF{
		1.0,
		2.0,
		3.0,
	}
	if monomer := storage.GetMonomer(testVector1); monomer == nil {
		t.Fatalf("New monomer of %v is nil", testVector1)
	}
	if monomer := storage.GetMonomer(testVector2); monomer == nil {
		t.Fatalf("New monomer of %v is nil", testVector2)
	}
	if !storage.remove(testVector2) {
		t.Fatalf("The vector of %v removal failed", testVector2)
	}

	if len(storage.Nodes) != 1 {
		t.Fatalf("The length of X axis values must be 1. Got: %d", len(storage.Nodes))
	}
	Yvalues := storage.Nodes[0]
	if Yvalues.Coordinate != testVector1[base.AxisX] {
		t.Fatalf("Wrong X value. Expected: %f, got: %f", testVector1[base.AxisX], Yvalues.Coordinate)
	}

	if len(Yvalues.Subnodes) != 1 {
		t.Fatalf("The length of Y axis values must be 1. Got: %d", len(Yvalues.Subnodes))
	}
	Zvalues := Yvalues.Subnodes[0]
	if Zvalues.Coordinate != testVector1[base.AxisY] {
		t.Fatalf("Wrong Y value. Expected: %f, got: %f", testVector1[base.AxisY], Zvalues.Coordinate)
	}

	if len(Zvalues.Subnodes) != 1 {
		t.Fatalf("The length of Y axis values must be 1. Got: %d", len(Yvalues.Subnodes))
	}
	node := Zvalues.Subnodes[0]
	if node.Coordinate != testVector1[base.AxisZ] {
		t.Fatalf("Wrong Z value. Expected: %f, got: %f", testVector1[base.AxisZ], node.Coordinate)
	}
}

func TestCreateField(t *testing.T) {
	realField := NewRealField([3][2]float64{
		{-1, 1},
		{-2, 2},
		{-3, 3},
	})
	spaceDimention := &globaldata.GetGlobalData().SpaceDimention
	if (*spaceDimention)[base.AxisX].Lower != -1 {
		t.Errorf("Lower X of the Space check failed. Expected: %d, got: %f", -1, (*spaceDimention)[base.AxisX].Lower)
	}
	if (*spaceDimention)[base.AxisX].Higher != 1 {
		t.Errorf("Higher X of the Space check failed. Expected: %d, got: %f", 1, (*spaceDimention)[base.AxisX].Higher)
	}
	if (*spaceDimention)[base.AxisY].Lower != -2 {
		t.Errorf("Lower Y of the Space check failed. Expected: %d, got: %f", -2, (*spaceDimention)[base.AxisY].Lower)
	}
	if (*spaceDimention)[base.AxisY].Higher != 2 {
		t.Errorf("Higher Y of the Space check failed. Expected: %d, got: %f", 2, (*spaceDimention)[base.AxisY].Higher)
	}
	if (*spaceDimention)[base.AxisZ].Lower != -3 {
		t.Errorf("Lower Z of the Space check failed. Expected: %d, got: %f", -3, (*spaceDimention)[base.AxisZ].Lower)
	}
	if (*spaceDimention)[base.AxisZ].Higher != 3 {
		t.Errorf("Higher Z of the Space check failed. Expected: %d, got: %f", 3, (*spaceDimention)[base.AxisZ].Higher)
	}

	if realField.monomers == nil {
		t.Error("realField.monomers is nil")
	}

	if realField.monomers2 == nil {
		t.Error("realField.monomers is nil")
	}
}

func TestMoveMonomerInRealField(t *testing.T) {
	realField := NewRealField([3][2]float64{
		{-3, 3},
		{-3, 3},
		{-3, 3},
	})
	initPosition := base.Vector3DF{
		0.0,
		1.0,
		2.0,
	}
	desiredPosition := base.Vector3DF{
		1.0,
		2.0,
		3.0,
	}
	monomer := realField.GetMonomerByCoords(initPosition)
	if monomer == nil {
		t.Fatalf("New monomer of %v is nil", initPosition)
	}
	if err := realField.MoveMonomer(monomer, desiredPosition); err != nil {
		t.Fatalf("Move monomer failed: %s", err.Error())
	}

	if len(realField.monomers2.Nodes) != 1 {
		t.Fatalf("The length of X axis values must be 1. Got: %d", len(realField.monomers2.Nodes))
	}
	Yvalues := realField.monomers2.Nodes[0]
	if Yvalues.Coordinate != desiredPosition[base.AxisX] {
		t.Fatalf("Wrong X value. Expected: %f, got: %f", desiredPosition[base.AxisX], Yvalues.Coordinate)
	}

	if len(Yvalues.Subnodes) != 1 {
		t.Fatalf("The length of Y axis values must be 1. Got: %d", len(Yvalues.Subnodes))
	}
	Zvalues := Yvalues.Subnodes[0]
	if Zvalues.Coordinate != desiredPosition[base.AxisY] {
		t.Fatalf("Wrong Y value. Expected: %f, got: %f", desiredPosition[base.AxisY], Zvalues.Coordinate)
	}

	if len(Zvalues.Subnodes) != 1 {
		t.Fatalf("The length of Y axis values must be 1. Got: %d", len(Yvalues.Subnodes))
	}
	node := Zvalues.Subnodes[0]
	if node.Coordinate != desiredPosition[base.AxisZ] {
		t.Fatalf("Wrong Z value. Expected: %f, got: %f", desiredPosition[base.AxisZ], node.Coordinate)
	}
}
