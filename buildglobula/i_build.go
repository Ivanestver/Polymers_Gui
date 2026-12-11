package buildglobula

import (
	"polymers/datatypes"
	"polymers/views"
)

type AlgType int

const (
	GlobulaBuildAlg AlgType = iota
	ThreadBuildAlg
	SurfaceBuildAlg
	PatternBuildAlg
	CrystallBuildAlg
	Crystall2BuildAlg
)

type ICalcAlg interface {
	Calc() []datatypes.IPolymer
	Renumber([]datatypes.IPolymer)
}

type ICalcAlgInputData interface {
	GetGlobulaType() views.GlobulaProperty
}

type ICalcAlgInputDataBuilder interface {
	CreateInputData(defaultParams []string) (ICalcAlgInputData, error)
}

type AbstractAlg[T ICalcAlgInputData] struct {
	inputData T
}

func CreateInputDataBuilder(algType AlgType) ICalcAlgInputDataBuilder {
	switch algType {
	case GlobulaBuildAlg:
		return GlobulaInputDataBuilder{}
	case ThreadBuildAlg:
		return ThreadInputDataBuilder{}
	case SurfaceBuildAlg:
		return SurfaceInputDataBuilder{}
	case PatternBuildAlg:
		return PatternInputDataBuilder{}
	case CrystallBuildAlg:
		return CrystallInputDataBuilder{}
	case Crystall2BuildAlg:
		return Crystall2InputDataBuilder{}
	default:
		return nil
	}
}

func CreateCalcAlg(inputData ICalcAlgInputData, algType AlgType) ICalcAlg {
	switch algType {
	case GlobulaBuildAlg:
		inp, ok := inputData.(GlobulaInputData)
		if ok {
			return &GlobulaCalcAlg{
				inputData: inp,
			}
		}
	case ThreadBuildAlg:
		inp, ok := inputData.(ThreadInputData)
		if ok {
			return &ThreadCalcAlg{
				inputData: inp,
			}
		}
	case SurfaceBuildAlg:
		inp, ok := inputData.(SurfaceInputData)
		if ok {
			return &SurfaceCalcAlg{
				inputData: inp,
			}
		}
	case PatternBuildAlg:
		inp, ok := inputData.(PatternInputData)
		if ok {
			return &PatternCalcAlg{
				inputData: inp,
			}
		}
	case CrystallBuildAlg:
		inp, ok := inputData.(CrystallInputData)
		if ok {
			return &CrystallCalcAlg{
				inputData: inp,
			}
		}
	case Crystall2BuildAlg:
		inp, ok := inputData.(Crystall2InputData)
		if ok {
			return &Crystall2CalcAlg{
				inputData: inp,
			}
		}
	default:
		return nil
	}
	return nil
}

func RenumberStraight(polymers []datatypes.IPolymer) {
	number := int64(1)
	for _, polymer := range polymers {
		for i := 0; i < polymer.Len(); i++ {
			mon := polymer.GetMonomerByIdx(i)
			mon.Number = number
			number++
		}
	}
}
