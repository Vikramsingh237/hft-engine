package feed

import "github.com/Vikramsingh237/hft-engine/internal/types"

type Feed interface {
	Run(onTick func(types.Tick)) error
}
